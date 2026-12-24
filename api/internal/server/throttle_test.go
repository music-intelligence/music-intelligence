package server

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// Two downloads share one speed, and both arrive whole; a range is served as asked.
func TestThrottleShared(t *testing.T) {
	data := bytes.Repeat([]byte("0123456789"), 100_000) // 1 MB
	th := newThrottle(1000)                             // 1 MB/s, so 1 MB at once and 1 MB more in about a second
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/flac")
		http.ServeContent(w, r, "", time.Time{}, th.file(r.Context(), bytes.NewReader(data)))
	}))
	defer srv.Close()
	get := func(rng string) []byte {
		req, _ := http.NewRequest("GET", srv.URL, nil)
		if rng != "" {
			req.Header.Set("Range", rng)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Error(err)
			return nil
		}
		defer res.Body.Close()
		b, err := io.ReadAll(res.Body)
		if err != nil {
			t.Error(err)
		}
		return b
	}
	start := time.Now()
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			if !bytes.Equal(get(""), data) {
				t.Error("the download differs")
			}
		})
	}
	wg.Wait()
	if took := time.Since(start); took < 800*time.Millisecond || took > 3*time.Second {
		t.Errorf("2 MB at 1 MB/s after a 1 MB burst took %v", took)
	}
	if got := get("bytes=5-14"); string(got) != "5678901234" {
		t.Errorf("range: %q", got)
	}
}

// A client that leaves does not keep its request waiting; no limit means the file itself.
func TestThrottleStops(t *testing.T) {
	th := newThrottle(1)
	th.bucket.Take(1 << 30)
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	if _, err := io.ReadAll(th.file(ctx, bytes.NewReader(make([]byte, 100)))); !errors.Is(err, context.Canceled) {
		t.Errorf("%v", err)
	}
	f := bytes.NewReader(nil)
	if newThrottle(0).file(ctx, f) != io.ReadSeeker(f) {
		t.Error("no limit should serve the file as it is")
	}
}
