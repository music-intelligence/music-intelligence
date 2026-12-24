package server

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestSocialText(t *testing.T) {
	link := "https://musicintelligence.xyz/n/33"
	for _, c := range []struct{ text, want string }{
		{"Acme Inc. filed [a suit](https://a.example). It names Koda v. Suno too, and says that both sides have been in talks about a licence since the spring of this year.\n\nMore here. A " + strings.Repeat("long ", 60) + "end.",
			"Acme Inc. filed a suit. It names Koda v. Suno too, and says that both sides have been in talks about a licence since the spring of this year.\n\nMore here."},
		{"", "The headline"},
	} {
		if got := socialText("The headline", c.text, link, 280); got != c.want+"\n\n"+link {
			t.Errorf("got %q", got)
		}
	}
	for _, long := range []string{strings.Repeat("word, ", 80), strings.Repeat("音楽", 200), strings.Repeat("LALAL.AI ", 40)} {
		got := strings.TrimSuffix(socialText("T", long, link, 280), "\n\n"+link)
		if n := socialLen(got); n > 280-2-len(link) || n < 215 || !strings.HasSuffix(got, "…") {
			t.Errorf("%d long: %q", n, got)
		}
	}
}

func TestSocialPost(t *testing.T) {
	link := "https://musicintelligence.xyz/n/33"
	if got := socialPost("One.\n\nTwo.", "T", "The story.", link, 280); got != "One.\n\nTwo.\n\n"+link {
		t.Errorf("written: %q", got)
	}
	if got := socialPost(strings.Repeat("x", 260), "T", "The story.", link, 280); got != "The story.\n\n"+link {
		t.Errorf("too long: %q", got)
	}
	if got := sentences("It plays MIDI. Then Suno. Then J. Cole v. Acme Inc. Next"); len(got) != 3 {
		t.Errorf("sentences: %q", got)
	}
}

// TestSocialSample prints the posts of real stories: NEWS_SAMPLE is an answer of /api/news.
func TestSocialSample(t *testing.T) {
	b, err := os.ReadFile(os.Getenv("NEWS_SAMPLE"))
	if err != nil {
		t.Skip("no NEWS_SAMPLE")
	}
	var in struct{ Items []newsItem }
	if err := json.Unmarshal(b, &in); err != nil {
		t.Fatal(err)
	}
	for _, n := range in.Items {
		link := "https://musicintelligence.xyz/n/" + strconv.FormatInt(n.ID, 10)
		got := socialText(n.Title, n.Dek, link, 280)
		t.Logf("%d characters\n%s\n", socialLen(strings.TrimSuffix(got, link))+len(link), got)
		if socialLen(strings.TrimSuffix(got, link))+len(link) > 280 {
			t.Error("too long")
		}
	}
}

// fakeTypefully keeps drafts in memory and answers as the v2 API does.
type fakeTypefully struct {
	mu     sync.Mutex
	drafts map[int64]map[string]any
	posts  int
	fail   int // answer new drafts with this status
}

func (f *fakeTypefully) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	say := func(status int, v any) { w.WriteHeader(status); _ = json.NewEncoder(w).Encode(v) }
	if r.Header.Get("Authorization") != "Bearer test-key" {
		say(401, map[string]any{"error": map[string]any{"message": "bad key"}})
		return
	}
	var in map[string]any
	_ = json.NewDecoder(r.Body).Decode(&in)
	switch p := r.URL.Path; {
	case p == "/v2/social-sets":
		say(200, map[string]any{"results": []any{map[string]any{"id": 7}}})
	case p == "/v2/social-sets/7/":
		say(200, map[string]any{"platforms": map[string]any{"x": map[string]any{"username": "mi"}, "bluesky": map[string]any{"username": "mi"}, "linkedin": nil, "substack": map[string]any{}}})
	case p == "/v2/social-sets/7/drafts" && r.Method == "POST":
		f.posts++
		if f.fail != 0 {
			say(f.fail, map[string]any{"error": map[string]any{"message": "no"}})
			return
		}
		id := int64(100 + f.posts)
		in["id"], in["status"] = id, "scheduled"
		f.drafts[id] = in
		say(201, in)
	default:
		for id, d := range f.drafts {
			if p != draftPath(7, id) {
				continue
			}
			switch r.Method {
			case "DELETE":
				delete(f.drafts, id)
				w.WriteHeader(204)
				return
			case "PATCH":
				d["platforms"] = in["platforms"]
			}
			say(200, d)
			return
		}
		say(404, map[string]any{})
	}
}

func (f *fakeTypefully) one(t *testing.T) (int64, map[string]any) {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.drafts) != 1 {
		t.Fatalf("%d drafts in Typefully, want 1", len(f.drafts))
	}
	for id, d := range f.drafts {
		return id, d
	}
	return 0, nil
}

// TestNewsSocial: a live story is scheduled once, an hour ahead; it follows corrections and
// withdrawal; an unanswered request is never repeated; a draft with a review note is announced once.
func TestNewsSocial(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://mib@localhost:54329/mib?sslmode=disable"
	}
	ctx := context.Background()
	srv, err := New(ctx, Config{DatabaseURL: dbURL, MediaDir: t.TempDir(), RPID: "localhost", RPName: "test", Origins: []string{testOrigin},
		SessionTTL: time.Hour, PublicURL: "https://example.org", TypefullyKey: "test-key"}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Skipf("database not available: %v", err)
	}
	defer srv.Close()
	var others int
	if err := srv.db.QueryRow(ctx, `SELECT count(*) FROM news n WHERE n.slug NOT LIKE 'test-social-%' AND (review_note <> '' AND review_alerted_at IS NULL
		OR `+newsPublished+` AND live_at > now() - interval '1 day' AND NOT EXISTS (SELECT 1 FROM news_social p WHERE p.news_id = n.id))
		OR EXISTS (SELECT 1 FROM news_social WHERE state IN ('creating', 'scheduled'))`).Scan(&others); err != nil {
		t.Skipf("migrations not applied: %v", err)
	}
	if others > 0 {
		t.Skip("this database has news of its own in progress")
	}
	f := &fakeTypefully{drafts: map[int64]map[string]any{}}
	ts := httptest.NewServer(f)
	defer ts.Close()
	srv.typefully.base = ts.URL
	var alerts []string
	srv.alertVia = func(s string) error { alerts = append(alerts, s); return nil }
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := srv.db.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	clean := func() {
		_, _ = srv.db.Exec(ctx, `DELETE FROM news_social WHERE news_id IN (SELECT id FROM news WHERE slug LIKE 'test-social-%') OR body LIKE '%/news/test-social-%'`)
		_, _ = srv.db.Exec(ctx, `DELETE FROM news WHERE slug LIKE 'test-social-%'`)
	}
	clean()
	defer clean()
	add := func(slug, status string) {
		t.Helper()
		exec(`INSERT INTO news (kind, slug, title, dek, section, status, published_at) VALUES ('brief', $1, 'Acme releases Song-1', 'It is open.', 'models', $2, now() - interval '2 days')`, slug, status)
	}
	state := func(slug string) (st string) {
		_ = srv.db.QueryRow(ctx, `SELECT p.state FROM news_social p JOIN news n ON n.id = p.news_id WHERE n.slug = $1`, slug).Scan(&st)
		return
	}

	add("test-social-1", "published")
	srv.newsTick(ctx)
	srv.newsTick(ctx)
	id, d := f.one(t)
	at, _ := time.Parse(time.RFC3339, d["publish_at"].(string))
	if in := time.Until(at); f.posts != 1 || in < 58*time.Minute || in > 61*time.Minute {
		t.Fatalf("%d posts, in %v", f.posts, in)
	}
	on := d["platforms"].(map[string]any)
	if len(on) != 2 || on["x"] == nil || on["bluesky"] == nil {
		t.Fatalf("networks: %v", on)
	}

	exec(`UPDATE news SET social = 'Written for the network.' WHERE slug = 'test-social-1'`)
	srv.newsTick(ctx)
	if _, d = f.one(t); !strings.Contains(mustJSON(d), "Written for the network.") {
		t.Fatalf("the written post is not used: %v", d)
	}
	// A correction puts the written post aside.
	exec(`UPDATE news SET dek = 'Acme corrects it.' WHERE slug = 'test-social-1'`)
	srv.newsTick(ctx)
	if _, d = f.one(t); !strings.Contains(mustJSON(d), "Acme corrects") || strings.Contains(mustJSON(d), "Written for") {
		t.Fatalf("not corrected: %v", d)
	}
	exec(`UPDATE news SET status = 'draft' WHERE slug = 'test-social-1'`)
	srv.newsTick(ctx)
	if len(f.drafts) != 0 || state("test-social-1") != "" {
		t.Fatalf("withdrawn, but still scheduled: %v", f.drafts)
	}
	exec(`UPDATE news SET status = 'published' WHERE slug = 'test-social-1'`)
	srv.newsTick(ctx)
	id, _ = f.one(t)

	// Its time comes and Typefully posts it; then a deleted story's post is cancelled.
	f.drafts[id]["status"] = "published"
	exec(`UPDATE news_social SET scheduled_for = now() - interval '5 minutes' WHERE draft_id = $1`, id)
	srv.newsTick(ctx)
	if st := state("test-social-1"); st != "posted" {
		t.Fatalf("state %q", st)
	}
	delete(f.drafts, id)
	add("test-social-2", "published")
	srv.newsTick(ctx)
	f.one(t)
	exec(`DELETE FROM news WHERE slug = 'test-social-2'`)
	srv.newsTick(ctx)
	if len(f.drafts) != 0 {
		t.Fatal("a deleted story is still scheduled")
	}

	// Cancelled in Typefully: it stays cancelled.
	add("test-social-3", "published")
	srv.newsTick(ctx)
	id, _ = f.one(t)
	delete(f.drafts, id)
	exec(`UPDATE news_social SET scheduled_for = now() - interval '5 minutes' WHERE draft_id = $1`, id)
	n := f.posts
	srv.newsTick(ctx)
	srv.newsTick(ctx)
	if st := state("test-social-3"); st != "cancelled" || f.posts != n {
		t.Fatalf("state %q, %d new posts", st, f.posts-n)
	}

	// A server error leaves open whether it was made: asked once, then reported.
	f.fail = 500
	add("test-social-4", "published")
	srv.newsTick(ctx)
	srv.newsTick(ctx)
	exec(`UPDATE news_social SET created_at = now() - interval '10 minutes' WHERE state = 'creating'`)
	srv.newsTick(ctx)
	if st := state("test-social-4"); st != "failed" || f.posts != n+1 || len(alerts) != 1 {
		t.Fatalf("state %q, %d tries, alerts %q", st, f.posts-n, alerts)
	}

	// Refused for the plan or the limit: nothing was made, so it is tried again, but not at once.
	f.fail = 402
	add("test-social-5", "published")
	srv.newsTick(ctx)
	srv.newsTick(ctx)
	if state("test-social-5") != "" || f.posts != n+2 || len(alerts) != 2 {
		t.Fatalf("%d tries, alerts %q", f.posts-n, alerts)
	}
	f.fail, srv.typefully.pause = 0, time.Time{}
	srv.newsTick(ctx)
	if st := state("test-social-5"); st != "scheduled" {
		t.Fatalf("state %q", st)
	}

	alerts = nil
	add("test-social-6", "draft")
	exec(`UPDATE news SET review_note = 'Two sources disagree.' WHERE slug = 'test-social-6'`)
	srv.newsTick(ctx)
	srv.newsTick(ctx)
	if len(alerts) != 1 || !strings.Contains(alerts[0], "Two sources disagree.") || !strings.Contains(alerts[0], "/admin/news/") {
		t.Fatalf("alerts %q", alerts)
	}
}

func mustJSON(v any) string { b, _ := json.Marshal(v); return string(b) }
