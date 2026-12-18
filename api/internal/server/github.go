package server

// The repository's star count for the homepage's "Star on GitHub" button,
// fetched from GitHub's public API at most every 15 minutes and shared by all
// visitors (GitHub allows 60 unauthenticated calls an hour). On failure the
// last count is kept; with none yet, the button shows no number.

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

const (
	githubRepo  = "music-intelligence/music-intelligence"
	githubEvery = 15 * time.Minute
)

var githubStars struct {
	sync.Mutex
	count   *int
	checked time.Time
}

func (s *Server) fetchStars(ctx context.Context) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/repos/"+githubRepo, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "mib-site")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return 0, &httpStatusError{res.StatusCode}
	}
	var body struct {
		Stars int `json:"stargazers_count"`
	}
	err = json.NewDecoder(res.Body).Decode(&body)
	return body.Stars, err
}

type httpStatusError struct{ code int }

func (e *httpStatusError) Error() string { return "github: " + http.StatusText(e.code) }

// GET /api/github: {repo, url, stars} (stars null when unknown).
func (s *Server) github(w http.ResponseWriter, r *http.Request) {
	githubStars.Lock()
	if time.Since(githubStars.checked) > githubEvery {
		githubStars.checked = time.Now() // one try per period, even when it fails
		if n, err := s.fetchStars(r.Context()); err != nil {
			s.log.Warn("github stars", "err", err)
		} else {
			githubStars.count = &n
		}
	}
	stars := githubStars.count
	githubStars.Unlock()
	w.Header().Set("Cache-Control", "public, max-age=300")
	writeJSON(w, http.StatusOK, map[string]any{"repo": githubRepo, "url": "https://github.com/" + githubRepo, "stars": stars})
}
