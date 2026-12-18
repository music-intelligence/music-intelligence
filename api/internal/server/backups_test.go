package server

import "testing"

func TestUnixStamp(t *testing.T) {
	for in, want := range map[string]string{
		"@1797566716":                 "2026-12-18T04:05:16Z",
		"Sat 2026-12-19 03:25:16 UTC": "2026-12-19T03:25:16Z",
		"":                            "",
		"n/a":                         "",
		"@0":                          "",
	} {
		got := unixStamp(in)
		if (got == nil) != (want == "") || (got != nil && got.Format("2006-01-02T15:04:05Z07:00") != want) {
			t.Errorf("unixStamp(%q) = %v, want %q", in, got, want)
		}
	}
}
