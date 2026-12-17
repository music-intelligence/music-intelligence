package server

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestNewsSlug(t *testing.T) {
	for in, want := range map[string]string{
		"Suno's v6, heard blind":    "sunos-v6-heard-blind",
		"  Música — généré par IA ": "musica-genere-par-ia",
		"!!!":                       "",
	} {
		if got := newsSlug(in); got != want {
			t.Errorf("newsSlug(%q) = %q; want %q", in, got, want)
		}
	}
}

// TestNewsFlow: only editors write; drafts and scheduled stories stay hidden until their time.
func TestNewsFlow(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://mib@localhost:54329/mib?sslmode=disable"
	}
	ctx := context.Background()
	srv, err := New(ctx, Config{
		DatabaseURL: dbURL, MediaDir: t.TempDir(), RPID: "localhost", RPName: "Music Intelligence test",
		Origins: []string{testOrigin}, SessionTTL: time.Hour,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Skipf("database not available: %v", err)
	}
	defer srv.Close()
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	jar, _ := cookiejar.New(nil)
	c := &client{t: t, base: ts.URL, http: &http.Client{Jar: jar}}

	var me Me
	if code := c.do("POST", "/api/guest", nil, &me); code != 200 {
		t.Fatalf("guest: %d", code)
	}
	slug := "test-news-" + time.Now().Format("150405.000000")
	slug = newsSlug(slug)
	defer func() {
		_, _ = srv.db.Exec(ctx, `DELETE FROM news WHERE slug LIKE 'test-news-%'`)
		_, _ = srv.db.Exec(ctx, `DELETE FROM users WHERE username = $1`, me.Username)
	}()

	story := map[string]any{"kind": "article", "slug": slug, "title": "A test story", "dek": "Why it matters.", "body": "One two three.", "section": "research", "status": "draft"}
	if code := c.do("POST", "/api/admin/news", story, nil); code != 403 {
		t.Fatalf("a non-editor writes: want 403, got %d", code)
	}
	if _, err := srv.db.Exec(ctx, `UPDATE users SET is_admin = true WHERE username = $1`, me.Username); err != nil {
		t.Fatal(err)
	}

	var saved newsItem
	if code := c.do("POST", "/api/admin/news", story, &saved); code != 200 || saved.ID == 0 || saved.Words != 3 || saved.PublishedAt != nil {
		t.Fatalf("save draft: %d %+v", code, saved)
	}
	if code := c.do("POST", "/api/admin/news", story, nil); code != 409 {
		t.Fatalf("same address twice: want 409, got %d", code)
	}
	srv.cache.forget()
	if code := c.do("GET", "/api/news/"+slug, nil, nil); code != 404 {
		t.Fatalf("a draft is public: %d", code)
	}

	// Scheduled for tomorrow: still hidden.
	story["status"] = "published"
	story["publishedAt"] = time.Now().Add(24 * time.Hour).Format(time.RFC3339)
	if code := c.do("PUT", "/api/admin/news/"+strconv.FormatInt(saved.ID, 10), story, nil); code != 200 {
		t.Fatalf("schedule: %d", code)
	}
	srv.cache.forget()
	if code := c.do("GET", "/api/news/"+slug, nil, nil); code != 404 {
		t.Fatalf("a scheduled story is public before its time: %d", code)
	}

	// Published now: listed, and readable with its body.
	delete(story, "publishedAt")
	if code := c.do("PUT", "/api/admin/news/"+strconv.FormatInt(saved.ID, 10), story, nil); code != 200 {
		t.Fatalf("publish: %d", code)
	}
	srv.cache.forget()
	var got newsItem
	if code := c.do("GET", "/api/news/"+slug, nil, &got); code != 200 || got.Body == nil || *got.Body != "One two three." || got.Author == nil {
		t.Fatalf("read: %d %+v", code, got)
	}
	var list struct{ Items []newsItem }
	if code := c.do("GET", "/api/news?kind=article&section=research", nil, &list); code != 200 || len(list.Items) == 0 || list.Items[0].Slug != slug || list.Items[0].Body != nil {
		t.Fatalf("list: %d %+v", code, list.Items)
	}
	if code := c.do("GET", "/api/news?section=nope", nil, nil); code != 400 {
		t.Fatalf("unknown section: want 400, got %d", code)
	}
	if code := c.do("POST", "/api/admin/news", map[string]any{"kind": "brief", "title": "No text", "section": "models", "status": "draft"}, nil); code != 400 {
		t.Fatalf("a brief without text: want 400, got %d", code)
	}
	long := map[string]any{"kind": "brief", "title": "Too long", "dek": strings.Repeat("word ", 110), "body": strings.Repeat("more ", 100), "section": "models", "status": "draft"}
	if code := c.do("POST", "/api/admin/news", long, nil); code != 400 {
		t.Fatalf("a brief over 1,000 characters: want 400, got %d", code)
	}
	// A brief comes whole in a list.
	brief := map[string]any{"kind": "brief", "slug": slug + "-brief", "title": "A short one", "dek": "It happened.", "body": "[More](/news).", "section": "models", "status": "published",
		"related": []string{"/models/google/lyria-4/", "/vendors/lalal", "/models/google/lyria-4"}}
	var b newsItem
	if code := c.do("POST", "/api/admin/news", brief, &b); code != 200 {
		t.Fatalf("brief: %d", code)
	}
	if len(b.Related) != 2 || b.Related[0] != "/models/google/lyria-4" || b.Related[1] != "/vendors/lalal" {
		t.Fatalf("related, tidied: %v", b.Related)
	}
	// The discussion: guests read but don't post; registered judges post; the author removes.
	thread := "/api/news/" + slug + "-brief/comments"
	if code := c.do("POST", thread, map[string]any{"body": "Hello"}, nil); code != 403 {
		t.Fatalf("a guest comments: want 403, got %d", code)
	}
	if _, err := srv.db.Exec(ctx, `UPDATE users SET kind = 'person' WHERE username = $1`, me.Username); err != nil {
		t.Fatal(err)
	}
	var cm newsComment
	if code := c.do("POST", thread, map[string]any{"body": "  Big if true.  "}, &cm); code != 200 || cm.Body != "Big if true." || cm.Author == nil {
		t.Fatalf("comment: %d %+v", code, cm)
	}
	if code := c.do("POST", thread, map[string]any{"body": " "}, nil); code != 400 {
		t.Fatalf("an empty comment: want 400, got %d", code)
	}
	var th struct{ Items []newsComment }
	if code := c.do("GET", thread, nil, &th); code != 200 || len(th.Items) != 1 {
		t.Fatalf("thread: %d %+v", code, th.Items)
	}
	var one newsItem
	if code := c.do("GET", "/api/news/"+slug+"-brief", nil, &one); code != 200 || one.Comments != 1 {
		t.Fatalf("comment count: %d %d", code, one.Comments)
	}
	if code := c.do("DELETE", "/api/news/comments/"+strconv.FormatInt(cm.ID, 10), nil, nil); code != 204 {
		t.Fatalf("remove comment: %d", code)
	}
	if code := c.do("GET", thread, nil, &th); code != 200 || len(th.Items) != 1 || !th.Items[0].Deleted || th.Items[0].Body != "" {
		t.Fatalf("removed comment: %d %+v", code, th.Items)
	}
	bad := map[string]any{"kind": "brief", "title": "Bad link", "dek": "Text.", "section": "models", "status": "draft", "related": []string{"https://example.com"}}
	if code := c.do("POST", "/api/admin/news", bad, nil); code != 400 {
		t.Fatalf("a related item off the site: want 400, got %d", code)
	}
	srv.cache.forget()
	if code := c.do("GET", "/api/news?kind=brief", nil, &list); code != 200 || len(list.Items) == 0 || list.Items[0].Body == nil || *list.Items[0].Body != "[More](/news)." {
		t.Fatalf("brief in a list: %d %+v", code, list.Items)
	}
	if code := c.do("DELETE", "/api/admin/news/"+strconv.FormatInt(saved.ID, 10), nil, nil); code != 204 {
		t.Fatalf("delete: %d", code)
	}
}

// TestNewsLinks: judges post and vote on links; the same page twice is one link; a story
// written from a link credits its poster with XP once it is published, and a story can't
// be published while it names a catalogue page that doesn't exist.
func TestNewsLinks(t *testing.T) {
	if got := newsLinkKey("https://www.Example.com/a/b/?utm_source=x&id=2#top"); got != "example.com/a/b?id=2" {
		t.Errorf("newsLinkKey = %q", got)
	}
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://mib@localhost:54329/mib?sslmode=disable"
	}
	ctx := context.Background()
	srv, err := New(ctx, Config{
		DatabaseURL: dbURL, MediaDir: t.TempDir(), RPID: "localhost", RPName: "Music Intelligence test",
		Origins: []string{testOrigin}, SessionTTL: time.Hour,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Skipf("database not available: %v", err)
	}
	defer srv.Close()
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	jar, _ := cookiejar.New(nil)
	c := &client{t: t, base: ts.URL, http: &http.Client{Jar: jar}}
	var me Me
	if code := c.do("POST", "/api/guest", nil, &me); code != 200 {
		t.Fatalf("guest: %d", code)
	}
	page := "https://example.org/test-link-" + strconv.FormatInt(time.Now().UnixNano(), 10)
	defer func() {
		_, _ = srv.db.Exec(ctx, `DELETE FROM news WHERE slug LIKE 'test-lead-%'`)
		_, _ = srv.db.Exec(ctx, `DELETE FROM news_links WHERE url LIKE 'https://example.org/test-link-%'`)
		_, _ = srv.db.Exec(ctx, `DELETE FROM users WHERE username = $1`, me.Username)
	}()

	post := map[string]any{"url": page, "title": "A test link about a model", "note": "Worth a look."}
	if code := c.do("POST", "/api/links", post, nil); code != 403 {
		t.Fatalf("a guest posted a link: %d", code)
	}
	if _, err := srv.db.Exec(ctx, `UPDATE users SET kind = 'person' WHERE username = $1`, me.Username); err != nil {
		t.Fatal(err)
	}
	if code := c.do("POST", "/api/links", map[string]any{"url": "https://musicintelligence.xyz/news", "title": "Our own page"}, nil); code != 400 {
		t.Errorf("own site: %d", code)
	}
	var made struct {
		Link      newsLinkItem `json:"link"`
		Duplicate bool         `json:"duplicate"`
	}
	if code := c.do("POST", "/api/links", post, &made); code != 200 || made.Duplicate || made.Link.Votes != 1 || !made.Link.Voted || !made.Link.Mine {
		t.Fatalf("post: %d %+v", code, made)
	}
	id := strconv.FormatInt(made.Link.ID, 10)
	if code := c.do("POST", "/api/links", map[string]any{"url": page + "/?utm_source=x"}, &made); code != 200 || !made.Duplicate || made.Link.Votes != 1 {
		t.Fatalf("the same page again: %d %+v", code, made)
	}
	var l newsLinkItem
	if code := c.do("POST", "/api/links/"+id+"/vote", map[string]any{"vote": false}, &l); code != 200 || l.Votes != 0 || l.Voted {
		t.Fatalf("unvote: %d %+v", code, l)
	}
	if code := c.do("POST", "/api/links/"+id+"/vote", map[string]any{"vote": true}, &l); code != 200 || l.Votes != 1 {
		t.Fatalf("vote: %d %+v", code, l)
	}
	var list struct {
		Items []newsLinkItem `json:"items"`
	}
	if code := c.do("GET", "/api/links?sort=new", nil, &list); code != 200 || len(list.Items) == 0 || list.Items[0].ID != made.Link.ID || list.Items[0].AINote != "" {
		t.Fatalf("list: %d %+v", code, list.Items)
	}
	if code := c.do("POST", "/api/links/"+id+"/comments", map[string]any{"body": "Good find."}, nil); code != 200 {
		t.Fatalf("comment on a link: %d", code)
	}
	if code := c.do("GET", "/api/links/"+id, nil, &l); code != 200 || l.Comments != 1 {
		t.Fatalf("one link: %d %+v", code, l)
	}

	// An editor writes the story from it.
	if _, err := srv.db.Exec(ctx, `UPDATE users SET is_admin = true WHERE username = $1`, me.Username); err != nil {
		t.Fatal(err)
	}
	var xp0 int
	_ = srv.db.QueryRow(ctx, `SELECT xp FROM users WHERE username = $1`, me.Username).Scan(&xp0)
	slug := newsSlug("test-lead-" + time.Now().Format("150405.000000"))
	story := map[string]any{"kind": "brief", "slug": slug, "title": "A story from a link", "dek": "What happened.", "section": "models",
		"status": "published", "publishedAt": time.Now().Add(-time.Minute), "lead": made.Link.ID, "related": []string{"/models/nobody/nothing-here"}}
	if code := c.do("POST", "/api/admin/news", story, nil); code != 400 {
		t.Fatalf("published with a page the catalogue lacks: %d", code)
	}
	story["related"] = []string{}
	var n newsItem
	if code := c.do("POST", "/api/admin/news", story, &n); code != 200 || n.Lead == nil || n.Lead.Username != me.Username {
		t.Fatalf("story from a link: %d %+v", code, n.Lead)
	}
	if code := c.do("GET", "/api/links/"+id, nil, &l); code != 200 || l.Status != "covered" || l.Story == nil || l.Story.Slug != slug {
		t.Fatalf("covered: %d %+v", code, l)
	}
	// Saving the story again earns nothing more.
	if code := c.do("PUT", "/api/admin/news/"+strconv.FormatInt(n.ID, 10), story, nil); code != 200 {
		t.Fatalf("resave: %d", code)
	}
	var xp1 int
	_ = srv.db.QueryRow(ctx, `SELECT xp FROM users WHERE username = $1`, me.Username).Scan(&xp1)
	if xp1-xp0 != xpNewsLead {
		t.Errorf("XP for the lead: +%d, want +%d", xp1-xp0, xpNewsLead)
	}
	if code := c.do("POST", "/api/admin/news/links/"+id+"/draft", nil, nil); code != 503 && code != 404 {
		t.Errorf("draft without a key: %d", code)
	}
}
