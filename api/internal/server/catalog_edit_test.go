package server

import (
	"bytes"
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

func TestChangedKeys(t *testing.T) {
	got := changedKeys([]byte(`{"a":1,"b":[1,2],"c":"x"}`), []byte(`{"a":1.0,"b":[2,1],"d":true}`))
	if !slices.Equal(got, []string{"b", "c", "d"}) {
		t.Fatalf("changed %v", got)
	}
	if got := changedKeys(nil, []byte(`{"a":1}`)); !slices.Equal(got, []string{"a"}) {
		t.Fatalf("created: %v", got)
	}
}

func TestVersionHyphen(t *testing.T) {
	for name, bad := range map[string]bool{"Suno v5": false, "Lyria 2-pro": true, "v6-mini": true, "Stable Audio 2.5": false, "ACE-Step 1.5 XL": false} {
		if versionHyphen.MatchString(name) != bad {
			t.Errorf("%q: want %v", name, bad)
		}
	}
}

func TestResolveTerms(t *testing.T) {
	reg := catalogDoc{
		"uses": []any{map[string]any{"id": "commercial", "group": "use", "label": "Commercial", "definition": " Selling. "}},
		"licences": []any{map[string]any{"id": "cc-by-nc-4.0", "name": "CC BY-NC 4.0", "kind": "open", "url": "https://x", "summary": "S ",
			"terms": map[string]any{"commercial": map[string]any{"answer": "no"}}}},
	}
	out := resolveTerms(catalogDoc{"licence": "cc-by-nc-4.0"}, reg).(catalogDoc)
	use := out["uses"].([]any)[0].(catalogDoc)
	if use["answer"] != "no" || use["exception"] != nil || use["definition"] != "Selling." {
		t.Fatalf("licence's answer: %v", use)
	}
	out = resolveTerms(catalogDoc{"licence": "cc-by-nc-4.0", "exceptions": map[string]any{"commercial": map[string]any{"answer": "yes"}}}, reg).(catalogDoc)
	if use := out["uses"].([]any)[0].(catalogDoc); use["answer"] != "yes" || use["exception"] != true {
		t.Fatalf("exception: %v", use)
	}
}

// TestCatalogEdit: a catalog key creates, saves and deletes entries through the checks,
// with a revision for each, and nothing else may.
func TestCatalogEdit(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://mib@localhost:54329/mib?sslmode=disable"
	}
	ctx := context.Background()
	srv, err := New(ctx, Config{
		DatabaseURL: dbURL, MediaDir: t.TempDir(), RPID: "localhost", RPName: "Music Intelligence test",
		Origins: []string{testOrigin}, SessionTTL: time.Hour, SchemaDir: "../../../packages/schemas",
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Skipf("database not available: %v", err)
	}
	defer srv.Close()
	if srv.schemas == nil {
		t.Skip("schemas not found")
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	const vendor, model = "zz-test-vendor", "zz-test-vendor/probe"
	var uid string
	if err := srv.db.QueryRow(ctx, `INSERT INTO users (username, webauthn_id, kind) VALUES ('zz-catalog-test', $1, 'service') RETURNING id::text`, []byte(randomToken(16))).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	cleanup := func() {
		_, _ = srv.db.Exec(ctx, `DELETE FROM models WHERE id = $1`, model)
		_, _ = srv.db.Exec(ctx, `DELETE FROM vendors WHERE id = $1`, vendor)
		_, _ = srv.db.Exec(ctx, `DELETE FROM catalog_revisions WHERE item_id IN ($1, $2)`, vendor, model)
		_, _ = srv.db.Exec(ctx, `DELETE FROM users WHERE id = $1`, uid)
	}
	defer cleanup()
	key := newAPIKey()
	if _, err := srv.db.Exec(ctx, `INSERT INTO api_keys (user_id, key_hash, prefix, scope) VALUES ($1, $2, 'mib_test', 'catalog')`, uid, hashToken(key)); err != nil {
		t.Fatal(err)
	}
	call := func(method, path, auth string, body any) (int, map[string]any) {
		var r io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			r = bytes.NewReader(b)
		}
		req, _ := http.NewRequest(method, ts.URL+path, r)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", testOrigin)
		if auth != "" {
			req.Header.Set("Authorization", "Bearer "+auth)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out
	}

	v := map[string]any{"id": vendor, "name": "ZZ Test", "url": "https://example.com"}
	if code, _ := call("PUT", "/api/admin/catalog/vendor/"+vendor, "", map[string]any{"doc": v, "source": "test"}); code != 401 {
		t.Fatalf("no key: %d", code)
	}
	code, out := call("PUT", "/api/admin/catalog/vendor/"+vendor, key, map[string]any{"doc": v, "source": "test"})
	if code != 200 || out["action"] != "create" {
		t.Fatalf("create vendor: %d %v", code, out)
	}
	m := map[string]any{"id": model, "vendor": vendor, "name": "Probe v2-mini", "weights": "closed", "capabilities": []string{"C1"},
		"kind": "model", "status": "available", "description": "A test model."}
	code, out = call("PUT", "/api/admin/catalog/model/"+model, key, map[string]any{"doc": m, "source": "test"})
	if code != 400 {
		t.Fatalf("hyphenated name saved: %d %v", code, out)
	}
	m["name"] = "Probe v2 mini"
	code, out = call("PUT", "/api/admin/catalog/model/"+model, key, map[string]any{"doc": m, "source": "test", "check": true})
	if code != 200 || len(out["errors"].([]any)) > 0 {
		t.Fatalf("check: %d %v", code, out)
	}
	if code, out = call("PUT", "/api/admin/catalog/model/"+model, key, map[string]any{"doc": m, "source": "test"}); code != 200 {
		t.Fatalf("create model: %d %v", code, out)
	}
	var name, vid string
	var meta map[string]any
	if err := srv.db.QueryRow(ctx, `SELECT name, vendor_id, meta FROM models WHERE id = $1`, model).Scan(&name, &vid, &meta); err != nil || name != "Probe v2 mini" || vid != vendor || meta["added"] == nil {
		t.Fatalf("derived columns: %v %q %q %v", err, name, vid, meta)
	}
	if code, _ := call("DELETE", "/api/admin/catalog/vendor/"+vendor, key, map[string]any{}); code != 409 {
		t.Fatalf("deleted a vendor with models: %d", code)
	}
	if code, _ := call("PUT", "/api/admin/catalog/model/"+model, key, map[string]any{"doc": m, "source": "test"}); code != 200 {
		t.Fatal("unchanged save")
	}
	var revs int
	_ = srv.db.QueryRow(ctx, `SELECT count(*) FROM catalog_revisions WHERE item_id = $1`, model).Scan(&revs)
	if revs != 1 {
		t.Fatalf("%d revisions for one change", revs)
	}
	if code, _ := call("DELETE", "/api/admin/catalog/model/"+model, key, map[string]any{"note": "test"}); code != 204 {
		t.Fatalf("delete model: %d", code)
	}
	if code, _ := call("DELETE", "/api/admin/catalog/vendor/"+vendor, key, map[string]any{}); code != 204 {
		t.Fatalf("delete vendor: %d", code)
	}
	// Hardware: the kind and its facts go together, and a related app shows on both pages.
	app := map[string]any{"id": "zz-test-app", "name": "ZZ App", "url": "https://example.com", "kinds": []string{"local"}, "app_type": "effects",
		"access": []string{"plugin"}, "plugin_formats": []string{"vst3"}, "description": "A test app.", "verified": "2026-12-19", "offers": []any{}}
	dev := map[string]any{"id": "zz-test-device", "name": "ZZ Pedal", "url": "https://example.com", "kinds": []string{"official", "device"},
		"related": []string{"zz-test-app"}, "description": "A test pedal.", "verified": "2026-12-19", "offers": []any{}}
	defer func() {
		_, _ = srv.db.Exec(ctx, `DELETE FROM services WHERE id IN ('zz-test-app', 'zz-test-device')`)
		_, _ = srv.db.Exec(ctx, `DELETE FROM catalog_revisions WHERE item_id IN ('zz-test-app', 'zz-test-device')`)
	}()
	put := func(id string, d map[string]any) (int, map[string]any) {
		return call("PUT", "/api/admin/catalog/service/"+id, key, map[string]any{"doc": d, "source": "test"})
	}
	if code, out := put("zz-test-app", app); code != 200 {
		t.Fatalf("create app: %d %v", code, out)
	}
	if code, _ := put("zz-test-device", dev); code != 400 {
		t.Fatalf("device without its facts saved: %d", code)
	}
	dev["device"] = map[string]any{"type": "effects", "status": "shipping", "ai": "Plays captures.", "source": "https://example.com", "runs": []string{"device"}}
	dev["kinds"] = []string{"device", "local"}
	if code, _ := put("zz-test-device", dev); code != 400 {
		t.Fatalf("a device that is also local software saved: %d", code)
	}
	dev["kinds"] = []string{"official", "device"}
	ev := map[string]any{"processor": map[string]any{"source": "https://example.com"}}
	dev["device"].(map[string]any)["evidence"] = ev
	if code, _ := put("zz-test-device", dev); code != 400 {
		t.Fatalf("evidence for a fact it doesn't state saved: %d", code)
	}
	delete(ev, "processor")
	ev["runs"] = map[string]any{"source": "https://example.com", "says": "It runs on the pedal."}
	dev["videos"] = []any{map[string]any{"url": "https://www.youtube.com/watch?v=9UBZNX5Usq8", "title": "A demo", "poster": "none.jpg"}}
	if code, _ := put("zz-test-device", dev); code != 400 {
		t.Fatalf("a video without its cover saved: %d", code)
	}
	delete(dev, "videos")
	if code, out := put("zz-test-device", dev); code != 200 {
		t.Fatalf("create device: %d %v", code, out)
	}
	for id, other := range map[string]string{"zz-test-app": "zz-test-device", "zz-test-device": "zz-test-app"} {
		_, sv := call("GET", "/api/services/"+id, "", nil)
		rel, _ := sv["related"].([]any)
		if len(rel) != 1 || rel[0].(map[string]any)["id"] != other {
			t.Fatalf("%s related: %v", id, sv["related"])
		}
	}
	if code, _ := call("DELETE", "/api/admin/catalog/service/zz-test-app", key, map[string]any{}); code != 409 {
		t.Fatalf("deleted an app a device names: %d", code)
	}
	res, err := http.Get(ts.URL + "/api/catalog/history?kind=model&id=" + model)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var h struct{ Items []catalogRevision }
	_ = json.NewDecoder(res.Body).Decode(&h)
	if len(h.Items) != 2 || h.Items[0].Action != "delete" || h.Items[1].Action != "create" {
		t.Fatalf("history: %+v", h.Items)
	}
}
