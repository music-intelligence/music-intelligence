package server

import (
	"reflect"
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestParseBridge(t *testing.T) {
	got := parseBridge(" general:#public , news:123 , bad, :x")
	want := map[string]string{"general": "public", "news": "123"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseBridge = %v", got)
	}
}

func TestDiscordText(t *testing.T) {
	users := []*discordgo.User{{ID: "1", Username: "Ana.Lee"}, {ID: "2", Username: "bob"}}
	chans := func(id string) string {
		if id == "9" {
			return "random"
		}
		return ""
	}
	cases := map[string]string{
		"hi <@1> and <@!2>":           "hi @analee and @bob",
		"<@3> unknown":                "@someone unknown",
		"see <#9> and <#8>":           "see #random and #channel",
		"ping <@&5>":                  "ping @role",
		"nice <:pog:123> <a:dance:4>": "nice :pog: :dance:",
		"at <t:0:R>":                  "at 1 Jan 1970 00:00 UTC",
	}
	for in, want := range cases {
		if got := discordText(in, users, chans, nil); got != want {
			t.Errorf("discordText(%q) = %q, want %q", in, got, want)
		}
	}
	if got := discordText("look", nil, chans, []string{"https://cdn.discordapp.com/a.png"}); got != "look\nhttps://cdn.discordapp.com/a.png" {
		t.Errorf("attachments: %q", got)
	}
	if got := discordText(strings.Repeat("x", 4000), nil, chans, nil); len([]rune(got)) != chatMaxRunes {
		t.Errorf("long message clipped to %d", len([]rune(got)))
	}
}

func TestDiscordContent(t *testing.T) {
	m := &chatMessage{Body: "hey <@123> @everyone <#4> <:x:1> <t:5>"}
	got := discordContent(m)
	for _, bad := range []string{"<@", "<#", "<:", "<t:"} {
		if strings.Contains(got, bad) {
			t.Errorf("discordContent kept %q: %q", bad, got)
		}
	}
	m = &chatMessage{Body: "agreed", Reply: &chatReply{Author: &chatAuthor{Username: "ana"}, Body: "this\nsong   rocks"}}
	if got := discordContent(m); got != "> ↪ **ana**: this song rocks\nagreed" {
		t.Errorf("reply: %q", got)
	}
	m = &chatMessage{Body: "x", Reply: &chatReply{Deleted: true}}
	if got := discordContent(m); !strings.HasPrefix(got, "> ↪ *removed message*") {
		t.Errorf("removed reply: %q", got)
	}
}

func TestDiscordOurs(t *testing.T) {
	person := &discordgo.Message{Author: &discordgo.User{ID: "1"}, Type: discordgo.MessageTypeDefault}
	bot := &discordgo.Message{Author: &discordgo.User{ID: "2", Bot: true}, Type: discordgo.MessageTypeDefault}
	hook := &discordgo.Message{Author: &discordgo.User{ID: "3"}, WebhookID: "77", Type: discordgo.MessageTypeDefault}
	join := &discordgo.Message{Author: &discordgo.User{ID: "4"}, Type: discordgo.MessageTypeGuildMemberJoin}
	if !ours(person) || ours(bot) || ours(hook) || ours(join) {
		t.Error("ours: only people's own messages come over, never our webhook's (no echo)")
	}
}

func TestNoMentions(t *testing.T) {
	if noMentions.Parse == nil || len(noMentions.Parse) != 0 {
		t.Error("webhook messages must allow no mentions")
	}
}

func TestDiscordBridgeOff(t *testing.T) {
	b, err := newDiscordBridge(nil, "", "")
	if b != nil || err != nil {
		t.Fatal("no token: no bridge")
	}
	// A nil bridge is safe to call.
	b.forward(&chatMessage{})
	b.forwardEdit(1)
	b.forwardDelete(1)
	if b.linkedName("general") != "" {
		t.Error("nil bridge links nothing")
	}
}
