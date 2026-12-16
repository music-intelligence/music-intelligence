package server

import "testing"

func TestCleanIdeaText(t *testing.T) {
	cases := []struct {
		in      string
		oneLine bool
		want    string
	}{
		{"  Rebook   in one tap  ", true, "Rebook in one tap"},
		{"line\nbreak in a title", true, "line break in a title"},
		{"bidi‮evil", true, "bidi evil"},
		{"a\r\nb", false, "a\nb"},
		{"a\n\n\n\nb", false, "a\n\nb"},
		{"  keep\n  indent  \n", false, "keep\n  indent"},
		{"<b>not html</b>", false, "<b>not html</b>"}, // stored as text; the page never renders it as HTML
	}
	for _, c := range cases {
		if got := cleanIdeaText(c.in, c.oneLine); got != c.want {
			t.Errorf("cleanIdeaText(%q, %v) = %q; want %q", c.in, c.oneLine, got, c.want)
		}
	}
}
