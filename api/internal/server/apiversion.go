package server

import (
	"net/http"
	"strings"
)

// The public API is versioned: /api/1/… on the site's own host, and /1/… on
// api.musicintelligence.xyz, which mirrors it (Caddy sends that host here whole).
// Both lead to the same handlers as the site's own unversioned /api/…, which
// the web app keeps using. apiVersion is the only version so far.
const apiVersion = "1"

// apiPath maps a public, versioned path to the handlers' own /api/… path; ok is
// false for paths that are not versioned (left as they are).
func apiPath(p string) (string, bool) {
	for _, prefix := range []string{"/api/" + apiVersion, "/" + apiVersion} {
		if rest, found := strings.CutPrefix(p, prefix); found && (rest == "" || rest[0] == '/') {
			return "/api" + rest, true
		}
	}
	return p, false
}

// versioned rewrites versioned paths before anything else sees them, so the
// origin check, the logs and the routes all work on the one canonical path.
// The bare root (only reached through the API host) says where things are.
func (s *Server) versioned(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			writeJSON(w, http.StatusOK, map[string]any{
				"name":    "Music Intelligence Benchmark API",
				"version": apiVersion,
				"base":    "/" + apiVersion + "/",
				"docs":    "https://musicintelligence.xyz/data",
			})
			return
		}
		if p, ok := apiPath(r.URL.Path); ok {
			r2 := r.Clone(r.Context())
			r2.URL.Path, r2.URL.RawPath = p, ""
			r2.RequestURI = r2.URL.RequestURI()
			r = r2
		}
		next.ServeHTTP(w, r)
	})
}
