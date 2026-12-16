package server

import (
	"strings"
	"testing"
)

func TestCleanName(t *testing.T) {
	cases := map[string]string{
		"  Ana   Lee ": "Ana Lee",
		"a\nb\tc":      "a b c",
		"x‮y":          "x y",
		"👩‍🎤 Singer":   "👩‍🎤 Singer",
		"":             "",
	}
	for in, want := range cases {
		if got, msg := cleanName(in); got != want || msg != "" {
			t.Errorf("cleanName(%q) = %q, %q", in, got, msg)
		}
	}
	if _, msg := cleanName(strings.Repeat("n", 33)); msg == "" {
		t.Error("33 characters should be refused")
	}
}
