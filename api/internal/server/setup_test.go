package server

import (
	"encoding/json"
	"testing"
)

func setupFixture(t *testing.T, stereoRight, hpRight, compRight int, bass []bool) setupTrials {
	t.Helper()
	var tr setupTrials
	side := []string{"left", "right", "left", "right"}
	m := map[string]any{"stereo": []map[string]any{}, "headphones": []map[string]any{}, "compression": []map[string]any{}}
	for i := 0; i < stereoTrials; i++ {
		ans := side[i]
		if i >= stereoRight {
			ans = "both"
		}
		m["stereo"] = append(m["stereo"].([]map[string]any), map[string]any{"side": side[i], "answer": ans})
	}
	for i := 0; i < headphoneTrials; i++ {
		ans := 2
		if i >= hpRight {
			ans = 3
		}
		m["headphones"] = append(m["headphones"].([]map[string]any), map[string]any{"target": 2, "answer": ans})
	}
	for i := 0; i < compressionTrials; i++ {
		ans := "a"
		if i >= compRight {
			ans = "b"
		}
		m["compression"] = append(m["compression"].([]map[string]any), map[string]any{"clip": "groove", "compressed": "a", "answer": ans})
	}
	if bass != nil {
		bs := []map[string]any{}
		for _, ok := range bass {
			ans := "a"
			if !ok {
				ans = "b"
			}
			bs = append(bs, map[string]any{"target": "a", "answer": ans})
		}
		m["bass"] = bs
	}
	raw, _ := json.Marshal(m)
	if err := json.Unmarshal(raw, &tr); err != nil {
		t.Fatal(err)
	}
	return tr
}

func TestScoreSetup(t *testing.T) {
	st, hp, comp, bass, scores, msg := scoreSetup(setupFixture(t, 4, 5, 5, []bool{true, true, true}))
	if msg != "" || !st || !hp || !comp || bass == nil || !*bass {
		t.Fatalf("all passed: got %v %v %v %v %q", st, hp, comp, bass, msg)
	}
	if scores["headphones"] != [2]int{5, 6} {
		t.Errorf("headphone score = %v", scores["headphones"])
	}
	st, hp, comp, bass, _, msg = scoreSetup(setupFixture(t, 3, 4, 4, []bool{true, false, true}))
	if msg != "" || st || hp || comp || bass == nil || *bass {
		t.Fatalf("all failed: got %v %v %v %v %q", st, hp, comp, bass, msg)
	}
	if _, _, _, bass, _, msg = scoreSetup(setupFixture(t, 4, 6, 6, nil)); msg != "" || bass != nil {
		t.Errorf("skipped bass should be nil, got %v %q", bass, msg)
	}
	short := setupFixture(t, 4, 6, 6, nil)
	short.Compression = short.Compression[:3]
	if _, _, _, _, _, msg = scoreSetup(short); msg == "" {
		t.Error("an incomplete check should be refused")
	}
	bad := setupFixture(t, 4, 6, 6, nil)
	bad.Headphones[0].Answer = 4
	if _, _, _, _, _, msg = scoreSetup(bad); msg == "" {
		t.Error("an answer out of range should be refused")
	}
}
