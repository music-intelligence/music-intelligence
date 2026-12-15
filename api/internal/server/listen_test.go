package server

import "testing"

// A short sound only has to be played to its end; a song for the protocol's seconds.
func TestListenNeed(t *testing.T) {
	for _, c := range []struct{ need, dur, want float64 }{
		{10, 180, 10},    // a song: the full rule
		{4, 1.5, 1.25},   // a kick: the whole sound, less the slack
		{4, 0.2, 0},      // shorter than the slack
		{4, 0, 4},        // length unknown: the full rule
		{10, 10.1, 9.85}, // just over the rule: still capped by the slack
	} {
		if got := listenNeed(c.need, c.dur); got < c.want-1e-9 || got > c.want+1e-9 {
			t.Errorf("listenNeed(%v, %v) = %v, want %v", c.need, c.dur, got, c.want)
		}
	}
}
