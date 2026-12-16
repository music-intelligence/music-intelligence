package server

import (
	"bytes"
	"net/http"
	"sync"
	"time"
)

// Public answers that are the same for everyone (rankings, the catalogue, counts)
// are built once and served from memory for a short while: every page of the web
// app asks for them, and building one means several queries and encoding up to a
// few hundred kilobytes of JSON. Votes reach a leaderboard through the ratings job
// every few seconds anyway, so a few seconds more of staleness changes nothing.

type sharedEntry struct {
	body    []byte
	header  http.Header
	expires time.Time
}

type sharedCache struct {
	mu      sync.Mutex
	entries map[string]*sharedEntry
	// building: one request builds an answer, others asking at the same time wait for it.
	building map[string]chan struct{}
}

func newSharedCache() *sharedCache {
	return &sharedCache{entries: map[string]*sharedEntry{}, building: map[string]chan struct{}{}}
}

// bufferWriter keeps a handler's answer to store it.
type bufferWriter struct {
	header http.Header
	status int
	buf    bytes.Buffer
}

func (b *bufferWriter) Header() http.Header         { return b.header }
func (b *bufferWriter) WriteHeader(status int)      { b.status = status }
func (b *bufferWriter) Write(p []byte) (int, error) { return b.buf.Write(p) }

// shared serves h's answer from memory for ttl. Only 200 answers are kept; the key
// is the path and query, so it must only wrap handlers whose answer does not depend
// on who asks.
func (s *Server) shared(ttl time.Duration, h http.HandlerFunc) http.HandlerFunc {
	c := s.cache
	return func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Path + "?" + r.URL.RawQuery
		for {
			c.mu.Lock()
			if e := c.entries[key]; e != nil && time.Now().Before(e.expires) {
				c.mu.Unlock()
				serveShared(w, e, "hit")
				return
			}
			wait, busy := c.building[key]
			if !busy {
				c.building[key] = make(chan struct{})
				c.mu.Unlock()
				break
			}
			c.mu.Unlock()
			select {
			case <-wait:
			case <-r.Context().Done():
				return
			}
		}
		bw := &bufferWriter{header: http.Header{}, status: http.StatusOK}
		func() {
			defer func() {
				c.mu.Lock()
				close(c.building[key])
				delete(c.building, key)
				c.mu.Unlock()
			}()
			h(bw, r)
			if bw.status == http.StatusOK {
				e := &sharedEntry{body: bytes.Clone(bw.buf.Bytes()), header: bw.header.Clone(), expires: time.Now().Add(ttl)}
				c.mu.Lock()
				if len(c.entries) > 2000 { // many distinct keys (slugs that do not exist, say): start over
					c.entries = map[string]*sharedEntry{}
				}
				c.entries[key] = e
				c.mu.Unlock()
			}
		}()
		for k, v := range bw.header {
			w.Header()[k] = v
		}
		w.Header().Set("X-Cache", "miss")
		w.WriteHeader(bw.status)
		_, _ = w.Write(bw.buf.Bytes())
	}
}

func serveShared(w http.ResponseWriter, e *sharedEntry, how string) {
	for k, v := range e.header {
		w.Header()[k] = v
	}
	w.Header().Set("X-Cache", how)
	_, _ = w.Write(e.body)
}

// forget drops every kept answer (after a change the catalogue or the rankings show).
func (c *sharedCache) forget() {
	c.mu.Lock()
	c.entries = map[string]*sharedEntry{}
	c.mu.Unlock()
}
