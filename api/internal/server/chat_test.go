package server

import (
	"strings"
	"testing"
)

func TestCleanChat(t *testing.T) {
	cases := []struct{ in, want, problem string }{
		{"hello", "hello", ""},
		{"  \n\n  ", "", "Write something first."},
		{"a\r\nb\rc", "a\nb\nc", ""},
		{"trail   \nx", "trail\nx", ""},
		{"a\n\n\n\n\nb", "a\n\n\nb", ""},
		{"bidi‮evil​zero", "bidievilzero", ""},
		{"bell\x07 nul\x00", "bell nul", ""},
		{"family 👨‍👩‍👧", "family 👨‍👩‍👧", ""},
		{"<script>alert(1)</script>", "<script>alert(1)</script>", ""}, // stored as text; never rendered as HTML
		{strings.Repeat("x", chatMaxRunes+1), "", "Keep a message under 2000 characters."},
		{strings.Repeat("x\n", chatMaxLines) + "x", "", "Keep a message under 60 lines."},
	}
	for _, c := range cases {
		got, problem := cleanChat(c.in)
		if got != c.want || problem != c.problem {
			t.Errorf("cleanChat(%q) = %q, %q; want %q, %q", c.in, got, problem, c.want, c.problem)
		}
	}
}

func TestMayPost(t *testing.T) {
	person, guest, judge, admin := &user{Kind: "person"}, &user{Kind: "guest"}, &user{Kind: "service"}, &user{Kind: "person", Admin: true}
	cases := []struct {
		u    *user
		post string
		want bool
	}{
		{person, "everyone", true}, {guest, "everyone", true}, {judge, "everyone", false}, {nil, "everyone", false},
		{person, "people", true}, {guest, "people", false},
		{person, "admins", false}, {admin, "admins", true}, {guest, "nonsense", false},
	}
	for _, c := range cases {
		if got := mayPost(c.u, c.post); got != c.want {
			t.Errorf("mayPost(%+v, %s) = %v", c.u, c.post, got)
		}
	}
}
