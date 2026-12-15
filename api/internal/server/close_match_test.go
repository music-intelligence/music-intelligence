package server

import (
	"math"
	"testing"
)

func TestExpectedWin(t *testing.T) {
	for _, c := range []struct{ ra, rb, want float64 }{
		{1000, 1000, 0.5},
		{1400, 1000, 10.0 / 11}, // 400 points: 10 to 1
		{1000, 1400, 1.0 / 11},
	} {
		if got := expectedWin(c.ra, c.rb); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("expectedWin(%v, %v) = %v, want %v", c.ra, c.rb, got, c.want)
		}
	}
}

func TestCloseMatch(t *testing.T) {
	// 70 points apart is a 60% favourite; 71 is just outside the band.
	settled := map[string]float64{"x/a": 1000, "x/b": 1030, "x/c": 1070, "x/d": 1072}
	cases := []struct {
		name      string
		a, b      string
		show      bool
		wantP     bool // expected_a recorded
		wantLabel *bool
	}{
		{"unsettled side", "x/a", "x/new", true, false, nil},
		{"close, shown", "x/a", "x/b", true, true, ptr(true)},
		{"close, held back", "x/b", "x/a", false, true, ptr(false)},
		{"edge of the band", "x/a", "x/c", true, true, ptr(true)},
		{"just outside", "x/a", "x/d", true, true, nil},
	}
	for _, c := range cases {
		p, label := closeMatch(settled, c.a, c.b, c.show)
		if (p != nil) != c.wantP {
			t.Errorf("%s: expected_a = %v, want set=%v", c.name, p, c.wantP)
		}
		if (label == nil) != (c.wantLabel == nil) || (label != nil && *label != *c.wantLabel) {
			t.Errorf("%s: close_label = %v, want %v", c.name, label, c.wantLabel)
		}
	}
	if p, _ := closeMatch(settled, "x/b", "x/a", true); p == nil || *p <= 0.5 {
		t.Errorf("the higher-rated A should be the favourite, got %v", p)
	}
}

func ptr[T any](v T) *T { return &v }
