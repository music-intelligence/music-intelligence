package server

import "testing"

func TestAPIPath(t *testing.T) {
	cases := []struct {
		in, want string
		ok       bool
	}{
		{"/api/1/models", "/api/models", true},
		{"/api/1", "/api", true},
		{"/1/models/suno/v5", "/api/models/suno/v5", true},
		{"/1/mcp/key", "/api/mcp/key", true},
		{"/api/models", "/api/models", false},
		{"/api/10/models", "/api/10/models", false},
		{"/1x", "/1x", false},
		{"/api/media/audio/ab/c.m4a", "/api/media/audio/ab/c.m4a", false},
	}
	for _, c := range cases {
		if got, ok := apiPath(c.in); got != c.want || ok != c.ok {
			t.Errorf("apiPath(%q) = %q, %v; want %q, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}
