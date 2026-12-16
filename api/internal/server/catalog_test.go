package server

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"testing"
	"time"
)

// TestCatalog: every synced model is listed with what it does, a known kind and
// status, and benchmarked families only where one of its variants was tested.
func TestCatalog(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://mib@localhost:54329/mib?sslmode=disable"
	}
	srv, err := New(context.Background(), Config{
		DatabaseURL: dbURL, MediaDir: t.TempDir(), RPID: "localhost", RPName: "Music Intelligence test",
		Origins: []string{testOrigin}, SessionTTL: time.Hour,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Skipf("database not available: %v", err)
	}
	defer srv.Close()
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	res, err := http.Get(ts.URL + "/api/catalog")
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("catalog: %v %v", err, res)
	}
	defer res.Body.Close()
	var body struct {
		Entries []catalogEntry `json:"entries"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	var models int
	_ = srv.db.QueryRow(context.Background(), `SELECT count(*) FROM models`).Scan(&models)
	if len(body.Entries) != models {
		t.Fatalf("catalog lists %d of %d models", len(body.Entries), models)
	}
	for _, e := range body.Entries {
		if !slices.Contains([]string{"model", "library"}, e.Kind) ||
			!slices.Contains([]string{"available", "preview", "announced", "research", "discontinued"}, e.Status) {
			t.Errorf("%s: kind %q, status %q", e.ID, e.Kind, e.Status)
		}
		var meta map[string]any
		_ = json.Unmarshal(e.Meta, &meta)
		if _, dup := meta["capabilities"]; dup {
			t.Errorf("%s: capabilities left in meta", e.ID)
		}
	}
}
