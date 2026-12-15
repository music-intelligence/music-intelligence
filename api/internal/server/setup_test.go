package server

import (
	"encoding/json"
	"testing"
	"time"
)

// setupFixture builds trials with the given number right per part; a negative
// count leaves the part out (not run). comp64 < 0 skips the 64 kbps level.
func setupFixture(t *testing.T, stereoRight, hpRight, comp32, comp64 int, bass []bool) setupTrials {
	t.Helper()
	m := map[string]any{}
	if stereoRight >= 0 {
		side := []string{"left", "right", "left", "right"}
		xs := []map[string]any{}
		for i := 0; i < stereoTrials; i++ {
			ans := side[i]
			if i >= stereoRight {
				ans = "both"
			}
			xs = append(xs, map[string]any{"side": side[i], "answer": ans})
		}
		m["stereo"] = xs
	}
	if hpRight >= 0 {
		xs := []map[string]any{}
		for i := 0; i < headphoneTrials; i++ {
			ans := 2
			if i >= hpRight {
				ans = 3
			}
			xs = append(xs, map[string]any{"target": 2, "answer": ans})
		}
		m["headphones"] = xs
	}
	if comp32 >= 0 {
		xs := []map[string]any{}
		level := func(kbps, n, right int) {
			for i := 0; i < n; i++ {
				ans := "a"
				if i >= right {
					ans = "b"
				}
				xs = append(xs, map[string]any{"kbps": kbps, "clip": "groove", "compressed": "a", "answer": ans})
			}
		}
		level(32, compression32, comp32)
		if comp64 >= 0 {
			level(64, compression64, comp64)
		}
		m["compression"] = xs
	}
	if bass != nil {
		xs := []map[string]any{}
		for _, ok := range bass {
			ans := "a"
			if !ok {
				ans = "b"
			}
			xs = append(xs, map[string]any{"target": "a", "answer": ans})
		}
		m["bass"] = xs
	}
	raw, _ := json.Marshal(m)
	var tr setupTrials
	if err := json.Unmarshal(raw, &tr); err != nil {
		t.Fatal(err)
	}
	return tr
}

func TestScoreSetup(t *testing.T) {
	is := func(p *bool, want bool) bool { return p != nil && *p == want }

	res, msg := scoreSetup(setupFixture(t, 4, 5, 4, 5, []bool{true, true, true}))
	if msg != "" || !is(res.Stereo, true) || !is(res.Headphones, true) || !is(res.Compression, true) || !is(res.Bass, true) {
		t.Fatalf("all passed: got %+v %q", res, msg)
	}
	if res.CompressionKbps == nil || *res.CompressionKbps != 64 {
		t.Errorf("64 kbps level passed: kbps = %v", res.CompressionKbps)
	}
	if res.Scores["headphones"] != [2]int{5, 6} || res.Scores["compression64"] != [2]int{5, 6} {
		t.Errorf("scores = %v", res.Scores)
	}

	res, msg = scoreSetup(setupFixture(t, 3, 4, 3, -1, []bool{true, false, true}))
	if msg != "" || !is(res.Stereo, false) || !is(res.Headphones, false) || !is(res.Compression, false) || !is(res.Bass, false) {
		t.Fatalf("all failed: got %+v %q", res, msg)
	}
	if res.CompressionKbps != nil {
		t.Errorf("32 kbps failed: kbps should be nil, got %v", *res.CompressionKbps)
	}

	// Heard 32 kbps; 64 kbps failed or not tried.
	for _, comp64 := range []int{4, -1} {
		res, _ = scoreSetup(setupFixture(t, -1, -1, 4, comp64, nil))
		if !is(res.Compression, true) || res.CompressionKbps == nil || *res.CompressionKbps != 32 {
			t.Errorf("64k=%d: got compression %v kbps %v", comp64, res.Compression, res.CompressionKbps)
		}
	}

	// One part alone is a check; the others stay nil.
	res, msg = scoreSetup(setupFixture(t, 4, -1, -1, -1, nil))
	if msg != "" || !is(res.Stereo, true) || res.Headphones != nil || res.Compression != nil || res.Bass != nil {
		t.Errorf("stereo only: got %+v %q", res, msg)
	}

	refused := map[string]setupTrials{
		"no part":                   setupFixture(t, -1, -1, -1, -1, nil),
		"64 kbps after a failed 32": setupFixture(t, -1, -1, 3, 6, nil),
	}
	short := setupFixture(t, 4, 6, 4, 6, nil)
	short.Headphones = short.Headphones[:3]
	refused["incomplete part"] = short
	bad := setupFixture(t, 4, 6, 4, -1, nil)
	bad.Headphones[0].Answer = 4
	refused["answer out of range"] = bad
	legacy := setupFixture(t, -1, -1, 4, -1, nil)
	legacy.Compression[0].Kbps = 0
	refused["compression without a level (old page)"] = legacy
	for name, tr := range refused {
		if _, msg := scoreSetup(tr); msg == "" {
			t.Errorf("%s should be refused", name)
		}
	}
}

func TestPartTimes(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	tr := setupFixture(t, 4, 6, -1, -1, nil)
	tr.At = map[string]time.Time{"stereo": now.Add(-10 * 24 * time.Hour), "headphones": now.Add(time.Hour), "bass": now.Add(-40 * 24 * time.Hour)}
	at, until, msg := partTimes(tr, now)
	if msg != "" {
		t.Fatal(msg)
	}
	if !at["headphones"].Equal(now) {
		t.Errorf("a time in the future becomes now, got %v", at["headphones"])
	}
	if _, ok := at["bass"]; ok {
		t.Error("a part not run gets no time, even if the page sent one")
	}
	if want := now.Add(20 * 24 * time.Hour); !until.Equal(want) {
		t.Errorf("valid until = %v, want %v (30 days after the oldest part)", until, want)
	}
	tr.At["stereo"] = now.Add(-31 * 24 * time.Hour)
	if _, _, msg = partTimes(tr, now); msg == "" {
		t.Error("a part older than 30 days should be refused")
	}
}
