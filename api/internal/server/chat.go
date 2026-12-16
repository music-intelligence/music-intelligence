package server

// Community chat, live over one WebSocket per browser tab.
//
// Channels are rows of chat_channels: the code knows none of them by name, so
// adding one is an INSERT. Each says who may post: everyone (guests too),
// people (registered accounts) or admins.
//
// Anyone may read: history is a plain GET, and a browser without an account
// may open the socket to follow along. Posting needs an account, a guest one
// being enough where the channel allows it (the web app starts one on the
// first message). AI judges signed in with a key only read.
//
// One socket carries every channel: the web app opens it on every page for a
// signed-in browser, so the sidebar can show how many messages are unread.
// How far each account has read is kept per channel (chat_reads).
//
// Messages are stored as the author typed them (markdown source). The server
// never turns them into HTML, and the web app parses them into a tree that it
// draws as text, so a message cannot carry markup or scripts.
//
// The hub lives in this process: the API runs as one process, so every
// socket sees every message.

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5"
)

const (
	chatMaxRunes  = 2000
	chatMaxLines  = 60
	chatPage      = 50
	chatReadLimit = 16 << 10
	// Unread counts stop here; the sidebar shows 99+.
	chatUnreadCap = 100
	// Sockets one client address may hold at once (tabs, devices behind one router).
	chatConnsPerAddr = 12
	// Posting budgets: per account, and per address for guests (who are cheap to make).
	chatBurst       = 5
	chatBurstWindow = 10 * time.Second
	chatGuestPerIP  = 20
	chatGuestWindow = time.Minute
	chatTypingEvery = 3 * time.Second
)

type chatAuthor struct {
	Username string `json:"username"`
	// Name: the display name they chose, shown before the @username (empty: none).
	Name      string  `json:"name,omitempty"`
	AvatarURL *string `json:"avatarUrl"`
	Kind      string  `json:"kind"`
	Admin     bool    `json:"admin,omitempty"`
}

func authorOf(u *user) chatAuthor {
	a := chatAuthor{Username: u.Username, Name: u.Name, Kind: u.Kind, Admin: u.Admin}
	if u.AvatarKey != nil {
		m := mediaURL(*u.AvatarKey)
		a.AvatarURL = &m
	}
	return a
}

type chatReply struct {
	ID      int64       `json:"id"`
	Author  *chatAuthor `json:"author"`
	Body    string      `json:"body"`
	Deleted bool        `json:"deleted,omitempty"`
}

type chatMessage struct {
	ID        int64      `json:"id"`
	Channel   string     `json:"channel"`
	Author    chatAuthor `json:"author"`
	Body      string     `json:"body"`
	CreatedAt time.Time  `json:"createdAt"`
	EditedAt  *time.Time `json:"editedAt,omitempty"`
	Reply     *chatReply `json:"reply,omitempty"`
	// Previews of the links in it, as far as they are fetched (linkpreview.go).
	Previews []linkPreview `json:"previews,omitempty"`
}

type chatChannel struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
	Topic string `json:"topic"`
	// Who may post: everyone, people or admins.
	Post string `json:"post"`
	// For a signed-in reader: the last message read, and how many since (capped), mentions among them.
	LastRead int64 `json:"lastRead"`
	Unread   int   `json:"unread"`
	Mentions int   `json:"mentions"`
	// The Discord channel it is bridged with ("public"), if any.
	Discord string `json:"discord,omitempty"`
}

// mayPost: people and guests post where the channel allows them; AI judges never.
func mayPost(u *user, post string) bool {
	if u == nil || (u.Kind != "person" && u.Kind != "guest") {
		return false
	}
	switch post {
	case "everyone":
		return true
	case "people":
		return u.Kind == "person"
	case "admins":
		return u.Admin
	}
	return false
}

// ── channels and history ──────────────────────────────────────

// chatChannels lists the open channels, with unread counts for a signed-in reader.
// Unread are others' messages after the last one read; an account that never
// opened a channel counts those since it was made. A mention is @username.
func (s *Server) chatChannels(ctx context.Context, u *user) ([]chatChannel, error) {
	var uid *string
	since := time.Now()
	mention := ""
	if u != nil {
		uid = &u.ID
		since = u.CreatedAt
		// Usernames are [a-z0-9_-] only, so the name needs no quoting in the pattern.
		mention = `(^|[^a-z0-9_-])@` + strings.ToLower(u.Username) + `([^a-z0-9_-]|$)`
	}
	rows, err := s.db.Query(ctx, `SELECT c.slug, c.title, c.topic, c.post, coalesce(r.last_read, 0),
			CASE WHEN $1::uuid IS NULL THEN 0 ELSE (SELECT count(*) FROM (SELECT 1 FROM chat_messages m
				WHERE m.channel = c.slug AND m.deleted_at IS NULL AND m.user_id IS DISTINCT FROM $1::uuid
				AND m.id > coalesce(r.last_read, 0) AND m.created_at > $2 LIMIT $4) x) END,
			CASE WHEN $1::uuid IS NULL THEN 0 ELSE (SELECT count(*) FROM (SELECT 1 FROM chat_messages m
				WHERE m.channel = c.slug AND m.deleted_at IS NULL AND m.user_id IS DISTINCT FROM $1::uuid
				AND m.id > coalesce(r.last_read, 0) AND m.created_at > $2 AND m.body ~* $3 LIMIT $4) y) END
		FROM chat_channels c LEFT JOIN chat_reads r ON r.channel = c.slug AND r.user_id = $1::uuid
		WHERE c.archived_at IS NULL ORDER BY c.sort, c.slug`, uid, since, mention, chatUnreadCap)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []chatChannel{}
	for rows.Next() {
		var c chatChannel
		if err := rows.Scan(&c.Slug, &c.Title, &c.Topic, &c.Post, &c.LastRead, &c.Unread, &c.Mentions); err != nil {
			return nil, err
		}
		c.Discord = s.discord.linkedName(c.Slug)
		out = append(out, c)
	}
	return out, rows.Err()
}

// GET /api/chat/channels
func (s *Server) listChatChannels(w http.ResponseWriter, r *http.Request) {
	u, _ := s.currentUser(r)
	cs, err := s.chatChannels(r.Context(), u)
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cs)
}

// channelPost: who may post in an open channel, or "" when there is no such channel.
func (s *Server) channelPost(ctx context.Context, slug string) string {
	var post string
	if err := s.db.QueryRow(ctx, `SELECT post FROM chat_channels WHERE slug = $1 AND archived_at IS NULL`, slug).Scan(&post); err != nil {
		return ""
	}
	return post
}

// A message's author is a Music Intelligence account, or (bridged from Discord) ext_author.
const chatSelect = `SELECT m.id, m.channel,
	coalesce(u.username, m.ext_author->>'name'), u.avatar_key, m.ext_author->>'avatar', coalesce(u.kind, m.ext_author->>'source'), coalesce(u.is_admin, false), coalesce(u.display_name, ''),
	m.body, m.created_at, m.edited_at,
	r.id, coalesce(ru.username, r.ext_author->>'name'), ru.avatar_key, r.ext_author->>'avatar', coalesce(ru.kind, r.ext_author->>'source'), coalesce(ru.is_admin, false), coalesce(ru.display_name, ''),
	left(r.body, 300), r.deleted_at IS NOT NULL
	FROM chat_messages m LEFT JOIN users u ON u.id = m.user_id
	LEFT JOIN chat_messages r ON r.id = m.reply_to
	LEFT JOIN users ru ON ru.id = r.user_id`

// avatarFor: a Music Intelligence account's picture, or a bridged author's (only from Discord's own CDN).
func avatarFor(key, ext *string) *string {
	if key != nil {
		u := mediaURL(*key)
		return &u
	}
	if ext != nil && strings.HasPrefix(*ext, "https://cdn.discordapp.com/") {
		return ext
	}
	return nil
}

func scanChat(rows pgx.Rows) ([]chatMessage, error) {
	out := []chatMessage{}
	for rows.Next() {
		var m chatMessage
		var av, extAv *string
		var rID *int64
		var rName, rAv, rExtAv, rKind, rBody, rDisplay *string
		var rAdmin, rDel *bool
		if err := rows.Scan(&m.ID, &m.Channel, &m.Author.Username, &av, &extAv, &m.Author.Kind, &m.Author.Admin, &m.Author.Name, &m.Body, &m.CreatedAt, &m.EditedAt,
			&rID, &rName, &rAv, &rExtAv, &rKind, &rAdmin, &rDisplay, &rBody, &rDel); err != nil {
			return nil, err
		}
		m.Author.AvatarURL = avatarFor(av, extAv)
		if rID != nil {
			rp := &chatReply{ID: *rID}
			if rDel != nil && *rDel {
				rp.Deleted = true
			} else if rName != nil {
				rp.Author = &chatAuthor{Username: *rName, Name: deref(rDisplay), Kind: deref(rKind), Admin: rAdmin != nil && *rAdmin, AvatarURL: avatarFor(rAv, rExtAv)}
				rp.Body = deref(rBody)
			}
			m.Reply = rp
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// GET /api/chat/channels/{slug}/messages?before=<id>: the newest page of a
// channel's messages (or the page before a message), oldest first, and
// whether there are older ones.
func (s *Server) chatMessages(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if s.channelPost(r.Context(), slug) == "" {
		writeErr(w, http.StatusNotFound, "not_found", "No such channel.")
		return
	}
	var before *int64
	if v := r.URL.Query().Get("before"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 1 {
			writeErr(w, http.StatusBadRequest, "bad_before", "Unknown message.")
			return
		}
		before = &n
	}
	rows, err := s.db.Query(r.Context(), chatSelect+`
		WHERE m.channel = $1 AND m.deleted_at IS NULL AND ($2::bigint IS NULL OR m.id < $2)
		ORDER BY m.id DESC LIMIT $3`, slug, before, chatPage+1)
	if err != nil {
		s.internal(w, err)
		return
	}
	defer rows.Close()
	msgs, err := scanChat(rows)
	if err != nil {
		s.internal(w, err)
		return
	}
	more := len(msgs) > chatPage
	if more {
		msgs = msgs[:chatPage]
	}
	slices.Reverse(msgs)
	s.attachPreviews(r.Context(), msgs)
	writeJSON(w, http.StatusOK, map[string]any{"messages": msgs, "more": more})
}

func (s *Server) chatMessage(ctx context.Context, id int64) (*chatMessage, error) {
	rows, err := s.db.Query(ctx, chatSelect+` WHERE m.id = $1`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	msgs, err := scanChat(rows)
	if err != nil || len(msgs) == 0 {
		return nil, err
	}
	s.attachPreviews(ctx, msgs)
	return &msgs[0], nil
}

// ── what may be posted ────────────────────────────────────────

// cleanChat returns the text as it will be stored, or a user-facing problem.
// Line ends become \n, control and invisible formatting characters go (except
// tab and newline; the zero-width joiner stays, emoji need it), trailing
// space goes, and more than two blank lines in a row become two.
func cleanChat(body string) (string, string) {
	body = strings.ToValidUTF8(body, "")
	body = strings.ReplaceAll(body, "\r\n", "\n")
	body = strings.ReplaceAll(body, "\r", "\n")
	var b strings.Builder
	for _, c := range body {
		switch {
		case c == '\n' || c == '\t' || c == '‍':
			b.WriteRune(c)
		case unicode.IsControl(c), unicode.Is(unicode.Cf, c):
			// dropped: control characters, bidi overrides, zero-width spaces
		default:
			b.WriteRune(c)
		}
	}
	lines := strings.Split(b.String(), "\n")
	out := make([]string, 0, len(lines))
	blank := 0
	for _, l := range lines {
		l = strings.TrimRightFunc(l, unicode.IsSpace)
		if l == "" {
			blank++
			if blank > 2 {
				continue
			}
		} else {
			blank = 0
		}
		out = append(out, l)
	}
	text := strings.Trim(strings.Join(out, "\n"), "\n")
	if strings.TrimSpace(text) == "" {
		return "", "Write something first."
	}
	if utf8.RuneCountInString(text) > chatMaxRunes {
		return "", "Keep a message under " + strconv.Itoa(chatMaxRunes) + " characters."
	}
	if strings.Count(text, "\n")+1 > chatMaxLines {
		return "", "Keep a message under " + strconv.Itoa(chatMaxLines) + " lines."
	}
	return text, ""
}

// ── the hub ───────────────────────────────────────────────────

type chatClient struct {
	conn       *websocket.Conn
	user       *user // nil: reading without an account
	addr       string
	send       chan []byte
	lastTyping time.Time
	once       sync.Once
}

func (c *chatClient) close(code websocket.StatusCode, reason string) {
	c.once.Do(func() { _ = c.conn.Close(code, reason) })
}

type chatHub struct {
	mu      sync.Mutex
	clients map[*chatClient]struct{}
	byAddr  map[string]int
}

func newChatHub() *chatHub {
	return &chatHub{clients: map[*chatClient]struct{}{}, byAddr: map[string]int{}}
}

func (h *chatHub) join(c *chatClient) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.byAddr[c.addr] >= chatConnsPerAddr {
		return false
	}
	h.clients[c] = struct{}{}
	h.byAddr[c.addr]++
	return true
}

func (h *chatHub) leave(c *chatClient) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clients[c]; !ok {
		return
	}
	delete(h.clients, c)
	if h.byAddr[c.addr]--; h.byAddr[c.addr] <= 0 {
		delete(h.byAddr, c.addr)
	}
}

// broadcast sends one event to every socket the filter keeps (nil: all); a
// socket too slow to keep up is closed.
func (h *chatHub) broadcast(v any, keep func(*chatClient) bool) {
	data, err := json.Marshal(v)
	if err != nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		if keep != nil && !keep(c) {
			continue
		}
		select {
		case c.send <- data:
		default:
			go c.close(websocket.StatusPolicyViolation, "too slow")
		}
	}
}

type chatPresence struct {
	Type    string       `json:"type"`
	Online  []chatAuthor `json:"online"`
	Readers int          `json:"readers"` // sockets without an account
}

// presence: who is here, each account once, people before guests.
func (h *chatHub) presence() chatPresence {
	h.mu.Lock()
	defer h.mu.Unlock()
	seen := map[string]bool{}
	p := chatPresence{Type: "presence", Online: []chatAuthor{}}
	for c := range h.clients {
		if c.user == nil {
			p.Readers++
			continue
		}
		if seen[c.user.ID] || c.user.Invisible {
			continue
		}
		seen[c.user.ID] = true
		p.Online = append(p.Online, authorOf(c.user))
	}
	slices.SortFunc(p.Online, func(a, b chatAuthor) int {
		if (a.Kind == "guest") != (b.Kind == "guest") {
			if a.Kind == "guest" {
				return 1
			}
			return -1
		}
		return strings.Compare(a.Username, b.Username)
	})
	return p
}

// refresh: an account changed its name or its invisibility; its open sockets
// take the change, and everyone gets the new presence.
func (h *chatHub) refresh(u *user) {
	h.mu.Lock()
	for c := range h.clients {
		if c.user != nil && c.user.ID == u.ID {
			nu := *c.user // a fresh copy, never a half-written one
			nu.Name, nu.Invisible = u.Name, u.Invisible
			c.user = &nu
		}
	}
	h.mu.Unlock()
	h.broadcast(h.presence(), nil)
}

func (h *chatHub) closeAll() {
	h.mu.Lock()
	cs := make([]*chatClient, 0, len(h.clients))
	for c := range h.clients {
		cs = append(cs, c)
	}
	h.mu.Unlock()
	for _, c := range cs {
		c.close(websocket.StatusGoingAway, "server restarting")
	}
}

// ── the socket ────────────────────────────────────────────────

type chatIn struct {
	Type    string `json:"type"` // send, edit, delete, typing, read
	Channel string `json:"channel"`
	Body    string `json:"body"`
	ID      int64  `json:"id"`
	ReplyTo *int64 `json:"replyTo"`
	Nonce   string `json:"nonce"`
}

// GET /api/chat/socket
func (s *Server) chatSocket(w http.ResponseWriter, r *http.Request) {
	// The session cookie rides along on a WebSocket from any site, so only this
	// site's own pages may open one (Cross-Site WebSocket Hijacking).
	if o := r.Header.Get("Origin"); o == "" || !slices.Contains(s.cfg.Origins, o) {
		writeErr(w, http.StatusForbidden, "bad_origin", "Request origin is not allowed.")
		return
	}
	u, err := s.currentUser(r)
	if err != nil {
		u = nil // a bad key reads like anyone else
	}
	channels, err := s.chatChannels(r.Context(), u)
	if err != nil {
		s.internal(w, err)
		return
	}
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true}) // origin checked above
	if err != nil {
		return
	}
	conn.SetReadLimit(chatReadLimit)
	c := &chatClient{conn: conn, user: u, addr: clientAddr(r), send: make(chan []byte, 64)}
	if !s.chat.join(c) {
		c.close(websocket.StatusTryAgainLater, "too many connections from here")
		return
	}
	defer func() {
		s.chat.leave(c)
		c.close(websocket.StatusNormalClosure, "")
		s.chat.broadcast(s.chat.presence(), nil)
	}()

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	go s.chatWriter(ctx, c, cancel)

	var me *chatAuthor
	if u != nil {
		a := authorOf(u)
		me = &a
	}
	s.chatSend(c, map[string]any{"type": "hello", "me": me, "channels": channels, "invisible": u != nil && u.Invisible})
	s.chat.broadcast(s.chat.presence(), nil)

	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		var in chatIn
		if json.Unmarshal(data, &in) != nil {
			continue
		}
		s.chatHandle(ctx, c, in)
	}
}

// chatWriter sends queued events and a ping every so often, so proxies keep the line open.
func (s *Server) chatWriter(ctx context.Context, c *chatClient, cancel context.CancelFunc) {
	defer cancel()
	ping := time.NewTicker(25 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case data := <-c.send:
			wctx, done := context.WithTimeout(ctx, 10*time.Second)
			err := c.conn.Write(wctx, websocket.MessageText, data)
			done()
			if err != nil {
				return
			}
		case <-ping.C:
			pctx, done := context.WithTimeout(ctx, 10*time.Second)
			err := c.conn.Ping(pctx)
			done()
			if err != nil {
				return
			}
		}
	}
}

func (s *Server) chatSend(c *chatClient, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		return
	}
	select {
	case c.send <- data:
	default:
	}
}

func (s *Server) chatErr(c *chatClient, in chatIn, code, msg string) {
	s.chatSend(c, map[string]any{"type": "error", "code": code, "error": msg, "nonce": in.Nonce, "channel": in.Channel})
}

func (s *Server) chatHandle(ctx context.Context, c *chatClient, in chatIn) {
	if len(in.Nonce) > 64 {
		in.Nonce = in.Nonce[:64]
	}
	u := c.user
	if u == nil {
		if in.Type == "send" {
			s.chatErr(c, in, "sign_in", "Join or start as a guest to post.")
		}
		return
	}
	dctx, done := context.WithTimeout(ctx, 5*time.Second)
	defer done()
	post := s.channelPost(dctx, in.Channel)
	if post == "" {
		s.chatErr(c, in, "no_channel", "No such channel.")
		return
	}
	sameUser := func(o *chatClient) bool { return o.user != nil && o.user.ID == u.ID }

	switch in.Type {
	case "read":
		// How far this account has read; never moves back. Its other tabs clear their counts too.
		if in.ID < 1 {
			return
		}
		if _, err := s.db.Exec(dctx, `INSERT INTO chat_reads (user_id, channel, last_read) VALUES ($1, $2, $3)
			ON CONFLICT (user_id, channel) DO UPDATE SET last_read = greatest(chat_reads.last_read, EXCLUDED.last_read)`,
			u.ID, in.Channel, in.ID); err != nil {
			s.log.Error("chat read", "err", err)
			return
		}
		s.chat.broadcast(map[string]any{"type": "read", "channel": in.Channel, "id": in.ID}, sameUser)

	case "typing":
		if !mayPost(u, post) || time.Since(c.lastTyping) < chatTypingEvery {
			return
		}
		c.lastTyping = time.Now()
		s.chat.broadcast(map[string]any{"type": "typing", "channel": in.Channel, "username": u.Username}, func(o *chatClient) bool { return o != c })

	case "send":
		if !mayPost(u, post) {
			msg := "Only registered judges can post here. Join to take part."
			if post == "admins" {
				msg = "Only the Music Intelligence team posts in this channel."
			} else if u.Kind == "service" {
				msg = "AI judges read the chat but do not post."
			}
			s.chatErr(c, in, "no_post", msg)
			return
		}
		body, problem := cleanChat(in.Body)
		if problem != "" {
			s.chatErr(c, in, "bad_body", problem)
			return
		}
		now := time.Now()
		if ok, wait := limits.take("chat|"+u.ID, chatBurst, chatBurstWindow, now); !ok {
			s.chatErr(c, in, "slow_down", "Slow down a little: try again in "+strconv.Itoa(int(wait.Seconds())+1)+" s.")
			return
		}
		if u.Kind == "guest" {
			if ok, _ := limits.take("chatip|"+c.addr, chatGuestPerIP, chatGuestWindow, now); !ok {
				s.chatErr(c, in, "slow_down", "Many guests are posting from here. Wait a minute, or join to post freely.")
				return
			}
		}
		var reply *int64
		if in.ReplyTo != nil {
			var ok bool
			if err := s.db.QueryRow(dctx, `SELECT EXISTS (SELECT 1 FROM chat_messages WHERE id = $1 AND channel = $2 AND deleted_at IS NULL)`,
				*in.ReplyTo, in.Channel).Scan(&ok); err == nil && ok {
				reply = in.ReplyTo
			}
		}
		var id int64
		if err := s.db.QueryRow(dctx, `INSERT INTO chat_messages (channel, user_id, body, reply_to) VALUES ($1, $2, $3, $4) RETURNING id`,
			in.Channel, u.ID, body, reply).Scan(&id); err != nil {
			s.log.Error("chat insert", "err", err)
			s.chatErr(c, in, "internal", "Could not post that. Try again.")
			return
		}
		// Your own message counts as read, in every tab.
		_, _ = s.db.Exec(dctx, `INSERT INTO chat_reads (user_id, channel, last_read) VALUES ($1, $2, $3)
			ON CONFLICT (user_id, channel) DO UPDATE SET last_read = greatest(chat_reads.last_read, EXCLUDED.last_read)`, u.ID, in.Channel, id)
		m, err := s.chatMessage(dctx, id)
		if err != nil || m == nil {
			s.log.Error("chat load", "err", err)
			return
		}
		s.chat.broadcast(map[string]any{"type": "message", "message": m, "nonce": in.Nonce}, nil)
		s.previewLinks(m)
		// Registered judges' messages go on to the bridged Discord channel; guests' stay here.
		if u.Kind == "person" {
			s.discord.forward(m)
		}

	case "edit":
		body, problem := cleanChat(in.Body)
		if problem != "" {
			s.chatErr(c, in, "bad_body", problem)
			return
		}
		if ok, _ := limits.take("chat|"+u.ID, chatBurst, chatBurstWindow, time.Now()); !ok {
			s.chatErr(c, in, "slow_down", "Slow down a little and try again.")
			return
		}
		var edited time.Time
		err := s.db.QueryRow(dctx, `UPDATE chat_messages SET body = $1, edited_at = now()
			WHERE id = $2 AND channel = $3 AND user_id = $4 AND deleted_at IS NULL AND body <> $1 RETURNING edited_at`,
			body, in.ID, in.Channel, u.ID).Scan(&edited)
		if isNotFound(err) {
			return // not theirs, gone, or unchanged
		} else if err != nil {
			s.log.Error("chat edit", "err", err)
			return
		}
		s.chatEdited(in.Channel, in.ID, body, edited)
		s.discord.forwardEdit(in.ID)

	case "delete":
		tag, err := s.db.Exec(dctx, `UPDATE chat_messages SET deleted_at = now(), deleted_by = $2
			WHERE id = $1 AND channel = $4 AND deleted_at IS NULL AND (user_id = $2 OR $3)`, in.ID, u.ID, u.Admin, in.Channel)
		if err != nil {
			s.log.Error("chat delete", "err", err)
			return
		}
		if tag.RowsAffected() == 1 {
			if u.Admin {
				s.log.Info("chat message removed", "id", in.ID, "by", u.Username)
			}
			s.chat.broadcast(map[string]any{"type": "delete", "channel": in.Channel, "id": in.ID}, nil)
			s.discord.forwardDelete(in.ID)
		}
	}
}

// chatEdited tells open chats about an edit, with the previews of the links
// it has now (kept ones at once; new ones follow when fetched).
func (s *Server) chatEdited(channel string, id int64, body string, edited time.Time) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	previews := []linkPreview{}
	m, err := s.chatMessage(ctx, id)
	if err == nil && m != nil && m.Previews != nil {
		previews = m.Previews
	}
	s.chat.broadcast(map[string]any{"type": "edit", "channel": channel, "id": id, "body": body, "editedAt": edited, "previews": previews}, nil)
	if m != nil {
		s.previewLinks(m)
	}
}
