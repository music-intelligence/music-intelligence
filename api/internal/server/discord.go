package server

// The chat bridged with Discord, both ways.
//
// In: a bot account listens to the linked Discord channels over Discord's
// gateway; a message posted, edited or deleted there is saved here (with the
// Discord author's name and picture, no Music Intelligence account) and sent to every open
// chat socket.
//
// Out: a registered judge's message is posted to the Discord channel through
// a webhook, under the judge's own name and picture; edits and deletes
// follow. Guests' messages stay on Music Intelligence. Nothing sent can ping anyone on
// Discord: every webhook message allows no mentions at all.
//
// Settings: DISCORD_BOT_TOKEN, and DISCORD_BRIDGE as "<our channel>:<theirs>"
// pairs, theirs by name or id ("public:public", the default). Without a
// token there is no bridge and nothing here runs.

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/bwmarrin/discordgo"
)

const (
	discordWebhookName = "Music Intelligence chat"
	discordMaxRunes    = 2000
)

type discordLink struct {
	slug, channelID, name, guildID string
	webhookID, webhookToken        string
}

type discordBridge struct {
	s    *Server
	dg   *discordgo.Session
	want map[string]string // our slug → their channel, by name or id
	jobs chan func()

	mu       sync.RWMutex
	byOurs   map[string]*discordLink
	byTheirs map[string]*discordLink
}

// parseBridge reads "public:public, news:123456" into our slug → theirs.
func parseBridge(spec string) map[string]string {
	out := map[string]string{}
	for _, pair := range strings.Split(spec, ",") {
		ours, theirs, ok := strings.Cut(strings.TrimSpace(pair), ":")
		ours, theirs = strings.TrimSpace(ours), strings.TrimPrefix(strings.TrimSpace(theirs), "#")
		if ok && ours != "" && theirs != "" {
			out[ours] = theirs
		}
	}
	return out
}

func newDiscordBridge(s *Server, token, spec string) (*discordBridge, error) {
	if token == "" {
		return nil, nil
	}
	if spec == "" {
		spec = "public:public"
	}
	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, err
	}
	dg.Identify.Intents = discordgo.IntentsGuilds | discordgo.IntentsGuildMessages | discordgo.IntentMessageContent
	b := &discordBridge{s: s, dg: dg, want: parseBridge(spec), jobs: make(chan func(), 512),
		byOurs: map[string]*discordLink{}, byTheirs: map[string]*discordLink{}}
	dg.AddHandler(b.onReady)
	dg.AddHandler(b.onCreate)
	dg.AddHandler(b.onUpdate)
	dg.AddHandler(b.onDelete)
	return b, nil
}

// run connects (discordgo reconnects by itself after that) and works the
// outgoing queue in order, so an edit never overtakes the message it edits.
func (b *discordBridge) run(ctx context.Context) {
	if err := b.dg.Open(); err != nil {
		b.s.log.Error("discord: could not connect", "err", err)
		return
	}
	defer b.dg.Close()
	for {
		select {
		case <-ctx.Done():
			return
		case job := <-b.jobs:
			job()
		}
	}
}

func (b *discordBridge) enqueue(job func()) {
	select {
	case b.jobs <- job:
	default:
		b.s.log.Warn("discord: outgoing queue full, message not bridged")
	}
}

// linkedName: the Discord channel our channel is bridged with, or "".
func (b *discordBridge) linkedName(slug string) string {
	if b == nil {
		return ""
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	if l := b.byOurs[slug]; l != nil {
		return l.name
	}
	return ""
}

func (b *discordBridge) link(slug string) *discordLink {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.byOurs[slug]
}

func (b *discordBridge) theirs(channelID string) *discordLink {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.byTheirs[channelID]
}

// onReady finds the linked channels in the bot's servers and a webhook in each (made if missing).
func (b *discordBridge) onReady(dg *discordgo.Session, r *discordgo.Ready) {
	for _, g := range r.Guilds {
		chans, err := dg.GuildChannels(g.ID)
		if err != nil {
			b.s.log.Error("discord: channels", "guild", g.ID, "err", err)
			continue
		}
		for ours, theirs := range b.want {
			for _, c := range chans {
				if c.Type != discordgo.ChannelTypeGuildText || (c.ID != theirs && c.Name != theirs) {
					continue
				}
				l := &discordLink{slug: ours, channelID: c.ID, name: c.Name, guildID: g.ID}
				if err := b.webhook(dg, l); err != nil {
					b.s.log.Error("discord: webhook (the bot needs Manage Webhooks in #"+c.Name+")", "err", err)
					continue
				}
				b.mu.Lock()
				b.byOurs[ours] = l
				b.byTheirs[c.ID] = l
				b.mu.Unlock()
				b.s.log.Info("discord: bridged", "ours", ours, "theirs", "#"+c.Name)
			}
		}
	}
	for ours, theirs := range b.want {
		if b.link(ours) == nil {
			b.s.log.Warn("discord: channel not found in the bot's servers", "ours", ours, "theirs", theirs)
		}
	}
}

func (b *discordBridge) webhook(dg *discordgo.Session, l *discordLink) error {
	hooks, err := dg.ChannelWebhooks(l.channelID)
	if err != nil {
		return err
	}
	for _, h := range hooks {
		if h.Name == discordWebhookName && h.Token != "" {
			l.webhookID, l.webhookToken = h.ID, h.Token
			return nil
		}
	}
	h, err := dg.WebhookCreate(l.channelID, discordWebhookName, "")
	if err != nil {
		return err
	}
	l.webhookID, l.webhookToken = h.ID, h.Token
	return nil
}

// ── Discord → Music Intelligence ─────────────────────────────────────────────

var (
	reDiscordUser    = regexp.MustCompile(`<@!?(\d+)>`)
	reDiscordChannel = regexp.MustCompile(`<#(\d+)>`)
	reDiscordRole    = regexp.MustCompile(`<@&(\d+)>`)
	reDiscordEmoji   = regexp.MustCompile(`<a?:([A-Za-z0-9_]{1,32}):\d+>`)
	reDiscordTime    = regexp.MustCompile(`<t:(-?\d{1,13})(?::[tTdDfFR])?>`)
	reMIBName        = regexp.MustCompile(`[^a-z0-9_-]`)
)

// mentionName: a Discord user as an @name our chat can show.
func mentionName(u *discordgo.User) string {
	n := reMIBName.ReplaceAllString(strings.ToLower(u.Username), "")
	if n == "" {
		return "someone"
	}
	return n
}

// discordText turns a Discord message's text into ours: user, channel and role
// mentions become plain words, custom emoji their :name:, timestamps a UTC
// time, and attachments links on their own lines.
func discordText(content string, mentions []*discordgo.User, channelName func(id string) string, attachments []string) string {
	names := map[string]string{}
	for _, u := range mentions {
		if u != nil {
			names[u.ID] = mentionName(u)
		}
	}
	content = reDiscordRole.ReplaceAllString(content, "@role")
	content = reDiscordUser.ReplaceAllStringFunc(content, func(m string) string {
		id := reDiscordUser.FindStringSubmatch(m)[1]
		if n := names[id]; n != "" {
			return "@" + n
		}
		return "@someone"
	})
	content = reDiscordChannel.ReplaceAllStringFunc(content, func(m string) string {
		if n := channelName(reDiscordChannel.FindStringSubmatch(m)[1]); n != "" {
			return "#" + n
		}
		return "#channel"
	})
	content = reDiscordEmoji.ReplaceAllString(content, ":$1:")
	content = reDiscordTime.ReplaceAllStringFunc(content, func(m string) string {
		var secs int64
		fmt.Sscan(reDiscordTime.FindStringSubmatch(m)[1], &secs)
		return time.Unix(secs, 0).UTC().Format("2 Jan 2006 15:04 UTC")
	})
	for _, a := range attachments {
		content += "\n" + a
	}
	return clip(strings.TrimSpace(content), chatMaxRunes, chatMaxLines)
}

// clip shortens text to the chat's limits, marking the cut.
func clip(s string, runes, lines int) string {
	if ls := strings.Split(s, "\n"); len(ls) > lines {
		s = strings.Join(ls[:lines], "\n")
	}
	if utf8.RuneCountInString(s) > runes {
		s = string([]rune(s)[:runes-1]) + "…"
	}
	return s
}

func (b *discordBridge) channelName(id string) string {
	if c, err := b.dg.State.Channel(id); err == nil {
		return c.Name
	}
	return ""
}

// ours: whether a Discord message is one to bring over (people only, never our own webhook or other bots).
func ours(m *discordgo.Message) bool {
	return m.Author != nil && !m.Author.Bot && m.WebhookID == "" &&
		(m.Type == discordgo.MessageTypeDefault || m.Type == discordgo.MessageTypeReply)
}

func (b *discordBridge) textOf(m *discordgo.Message) string {
	var files []string
	for _, a := range m.Attachments {
		if safe := strings.HasPrefix(a.URL, "https://"); safe {
			files = append(files, a.URL)
		}
	}
	for _, st := range m.StickerItems {
		files = append(files, "["+st.Name+" sticker]")
	}
	return discordText(m.Content, m.Mentions, b.channelName, files)
}

func (b *discordBridge) onCreate(dg *discordgo.Session, e *discordgo.MessageCreate) {
	l := b.theirs(e.ChannelID)
	if l == nil || !ours(e.Message) {
		return
	}
	body, problem := cleanChat(b.textOf(e.Message))
	if problem != "" {
		return
	}
	name := e.Author.GlobalName
	if e.Member != nil && e.Member.Nick != "" {
		name = e.Member.Nick
	}
	if name == "" {
		name = e.Author.Username
	}
	name, _ = cleanChat(strings.ReplaceAll(name, "\n", " "))
	name = clip(name, 32, 1)
	if name == "" {
		name = e.Author.Username
	}
	author, _ := json.Marshal(map[string]string{"source": "discord", "id": e.Author.ID, "name": name, "avatar": e.Author.AvatarURL("64")})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var reply *int64
	if e.MessageReference != nil && e.MessageReference.MessageID != "" {
		var id int64
		if b.s.db.QueryRow(ctx, `SELECT id FROM chat_messages WHERE discord_id = $1 AND deleted_at IS NULL`, e.MessageReference.MessageID).Scan(&id) == nil {
			reply = &id
		}
	}
	var id int64
	err := b.s.db.QueryRow(ctx, `INSERT INTO chat_messages (channel, ext_author, body, reply_to, discord_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (discord_id) DO NOTHING RETURNING id`,
		l.slug, author, body, reply, e.ID, e.Timestamp).Scan(&id)
	if isNotFound(err) {
		return // seen already
	} else if err != nil {
		b.s.log.Error("discord: save", "err", err)
		return
	}
	if m, err := b.s.chatMessage(ctx, id); err == nil && m != nil {
		b.s.chat.broadcast(map[string]any{"type": "message", "message": m}, nil)
		b.s.previewLinks(m)
	}
}

func (b *discordBridge) onUpdate(dg *discordgo.Session, e *discordgo.MessageUpdate) {
	// An update without text (a link preview filled in) changes nothing here.
	if e.Message == nil || b.theirs(e.ChannelID) == nil || !ours(e.Message) || (e.Content == "" && len(e.Attachments) == 0) {
		return
	}
	body, problem := cleanChat(b.textOf(e.Message))
	if problem != "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var id int64
	var channel string
	var edited time.Time
	err := b.s.db.QueryRow(ctx, `UPDATE chat_messages SET body = $1, edited_at = now()
		WHERE discord_id = $2 AND deleted_at IS NULL AND body <> $1 RETURNING id, channel, edited_at`, body, e.ID).Scan(&id, &channel, &edited)
	if err != nil {
		return
	}
	b.s.chatEdited(channel, id, body, edited)
}

// onDelete: removed on Discord (by its author or a moderator, ours included) is removed here.
func (b *discordBridge) onDelete(dg *discordgo.Session, e *discordgo.MessageDelete) {
	if e.Message == nil || b.theirs(e.ChannelID) == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var id int64
	var channel string
	if b.s.db.QueryRow(ctx, `UPDATE chat_messages SET deleted_at = now() WHERE discord_id = $1 AND deleted_at IS NULL RETURNING id, channel`,
		e.ID).Scan(&id, &channel) == nil {
		b.s.chat.broadcast(map[string]any{"type": "delete", "channel": channel, "id": id}, nil)
	}
}

// ── Music Intelligence → Discord ─────────────────────────────────────────────

var reDiscordSyntax = regexp.MustCompile(`<([@#:]|a:|t:)`)

// discordContent: our message as Discord text. A reply is quoted above it (a
// webhook cannot make a real reply), and Discord's own <@id>-style syntax is
// broken up so nobody's message can pose as a mention or a channel there.
func discordContent(m *chatMessage) string {
	body := reDiscordSyntax.ReplaceAllString(m.Body, "<​$1")
	if m.Reply != nil {
		quote := "> ↪ *removed message*"
		if !m.Reply.Deleted && m.Reply.Author != nil {
			q := strings.Join(strings.Fields(m.Reply.Body), " ")
			quote = "> ↪ **" + m.Reply.Author.Username + "**: " + clip(reDiscordSyntax.ReplaceAllString(q, "<​$1"), 120, 1)
		}
		body = quote + "\n" + body
	}
	return clip(body, discordMaxRunes, 1000)
}

// avatarURL: a Music Intelligence picture at its public address, which Discord fetches itself.
func (b *discordBridge) avatarURL(a chatAuthor) string {
	if a.AvatarURL == nil {
		return ""
	}
	if strings.HasPrefix(*a.AvatarURL, "https://") {
		return *a.AvatarURL
	}
	if strings.HasPrefix(b.s.cfg.PublicURL, "https://") {
		return strings.TrimSuffix(b.s.cfg.PublicURL, "/") + *a.AvatarURL
	}
	return ""
}

var noMentions = &discordgo.MessageAllowedMentions{Parse: []discordgo.AllowedMentionType{}}

// forward posts a new message to the bridged Discord channel.
func (b *discordBridge) forward(m *chatMessage) {
	if b == nil {
		return
	}
	l := b.link(m.Channel)
	if l == nil {
		return
	}
	msg := *m
	b.enqueue(func() {
		sent, err := b.dg.WebhookExecute(l.webhookID, l.webhookToken, true, &discordgo.WebhookParams{
			Content:         discordContent(&msg),
			Username:        clip(displayOf(msg.Author), 58, 1) + " · Music Intelligence",
			AvatarURL:       b.avatarURL(msg.Author),
			AllowedMentions: noMentions,
		})
		if err != nil {
			b.s.log.Error("discord: send", "err", err)
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = b.s.db.Exec(ctx, `UPDATE chat_messages SET discord_id = $1 WHERE id = $2`, sent.ID, msg.ID)
	})
}

// forwardEdit sends an edit of a message that went to Discord.
func (b *discordBridge) forwardEdit(id int64) {
	if b == nil {
		return
	}
	b.enqueue(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		var did *string
		if b.s.db.QueryRow(ctx, `SELECT discord_id FROM chat_messages WHERE id = $1 AND user_id IS NOT NULL`, id).Scan(&did) != nil || did == nil {
			return
		}
		m, err := b.s.chatMessage(ctx, id)
		if err != nil || m == nil {
			return
		}
		l := b.link(m.Channel)
		if l == nil {
			return
		}
		content := discordContent(m)
		if _, err := b.dg.WebhookMessageEdit(l.webhookID, l.webhookToken, *did, &discordgo.WebhookEdit{Content: &content, AllowedMentions: noMentions}); err != nil {
			b.s.log.Error("discord: edit", "err", err)
		}
	})
}

// forwardDelete removes a message on Discord too: ours through the webhook,
// one written on Discord with the bot (which needs Manage Messages for that).
func (b *discordBridge) forwardDelete(id int64) {
	if b == nil {
		return
	}
	b.enqueue(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		var did *string
		var channel string
		var fromDiscord bool
		if b.s.db.QueryRow(ctx, `SELECT discord_id, channel, user_id IS NULL FROM chat_messages WHERE id = $1`, id).Scan(&did, &channel, &fromDiscord) != nil || did == nil {
			return
		}
		l := b.link(channel)
		if l == nil {
			return
		}
		var err error
		if fromDiscord {
			err = b.dg.ChannelMessageDelete(l.channelID, *did)
		} else {
			err = b.dg.WebhookMessageDelete(l.webhookID, l.webhookToken, *did)
		}
		if err != nil {
			b.s.log.Warn("discord: delete", "err", err)
		}
	})
}

// displayOf: the name they go by, or their username.
func displayOf(a chatAuthor) string {
	if a.Name != "" {
		return a.Name
	}
	return a.Username
}
