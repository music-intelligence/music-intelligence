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
	"strings"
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
	testDatasets(t, srv, key, call)
	testPapers(t, srv, key, call)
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

// testDatasets: a dataset's origin needs a source, a pirated one has no download link, and
// what a model says about its training data agrees with the datasets it names.
func testDatasets(t *testing.T, srv *Server, key string, call func(method, path, auth string, body any) (int, map[string]any)) {
	ctx := context.Background()
	const ds, vendor, model = "zz-test-dataset", "zz-test-data-vendor", "zz-test-data-vendor/trained"
	defer func() {
		_, _ = srv.db.Exec(ctx, `DELETE FROM models WHERE id = $1`, model)
		_, _ = srv.db.Exec(ctx, `DELETE FROM datasets WHERE id = $1`, ds)
		_, _ = srv.db.Exec(ctx, `DELETE FROM vendors WHERE id = $1`, vendor)
		_, _ = srv.db.Exec(ctx, `DELETE FROM catalog_revisions WHERE item_id IN ($1, $2, $3)`, ds, vendor, model)
	}()
	put := func(kind, id string, d map[string]any) (int, map[string]any) {
		return call("PUT", "/api/admin/catalog/"+kind+"/"+id, key, map[string]any{"doc": d, "source": "test"})
	}
	const src = "https://example.com/paper"
	music := map[string]any{"value": "pirated"}
	d := map[string]any{"id": ds, "name": "ZZ Dataset", "url": src, "publisher": "ZZ Lab", "vendor": vendor, "description": "A test dataset.",
		"used_for": []string{"training", "testing"}, "contents": []string{"stems"}, "size": map[string]any{"items": 150, "unit": "songs", "hours": 9.8},
		"music_source": music, "verified": "2026-12-20"}
	if code, out := put("dataset", ds, d); code != 400 {
		t.Fatalf("an origin without its source saved: %d %v", code, out)
	}
	music["source"] = src
	if code, out := put("dataset", ds, d); code != 400 {
		t.Fatalf("an unknown vendor saved: %d %v", code, out)
	}
	if code, out := put("vendor", vendor, map[string]any{"id": vendor, "name": "ZZ Lab"}); code != 200 {
		t.Fatalf("create vendor: %d %v", code, out)
	}
	link := map[string]any{"label": "Files", "url": "https://example.com/files", "type": "download"}
	d["links"] = []any{link}
	if code, out := put("dataset", ds, d); code != 400 {
		t.Fatalf("a pirated dataset with a download link saved: %d %v", code, out)
	}
	link["url"], link["type"] = "magnet:?xt=urn:btih:0", "coverage"
	if code, out := put("dataset", ds, d); code != 400 {
		t.Fatalf("a magnet link saved: %d %v", code, out)
	}
	link["url"] = "https://example.com/news"
	if code, out := put("dataset", ds, d); code != 200 || out["action"] != "create" {
		t.Fatalf("create dataset: %d %v", code, out)
	}

	named := map[string]any{"dataset": "zz-no-such-dataset", "basis": "alleged", "source": src}
	training := map[string]any{"disclosure": "not-disclosed", "as_of": "2026-12-20", "datasets": []any{named}}
	m := map[string]any{"id": model, "vendor": vendor, "name": "Trained", "weights": "closed", "capabilities": []string{"C1"}, "training": training}
	if code, out := put("model", model, m); code != 400 {
		t.Fatalf("an unknown dataset saved: %d %v", code, out)
	}
	named["dataset"] = ds
	training["disclosure"] = "partly"
	if code, out := put("model", model, m); code != 400 {
		t.Fatalf("partly disclosed on an allegation alone: %d %v", code, out)
	}
	named["basis"], training["disclosure"] = "maker", "not-disclosed"
	if code, out := put("model", model, m); code != 400 {
		t.Fatalf("not disclosed, yet stated by the maker: %d %v", code, out)
	}
	// An allegation can stand beside a maker that says nothing.
	named["basis"] = "alleged"
	if code, out := put("model", model, m); code != 200 {
		t.Fatalf("create model: %d %v", code, out)
	}

	if code, _ := call("DELETE", "/api/admin/catalog/dataset/"+ds, key, map[string]any{}); code != 409 {
		t.Fatalf("deleted a dataset a model names: %d", code)
	}
	if code, _ := call("DELETE", "/api/admin/catalog/vendor/"+vendor, key, map[string]any{}); code != 409 {
		t.Fatalf("deleted a vendor with a dataset: %d", code)
	}
	has := func(path, field, id string) bool {
		_, out := call("GET", path, "", nil)
		list, _ := out[field].([]any)
		return slices.ContainsFunc(list, func(x any) bool {
			row := x.(map[string]any)
			return row["id"] == id || row["itemId"] == id
		})
	}
	// While datasetsPublic is off, only admins see datasets and training data: everyone else gets
	// neither, anywhere. Once it is on, visitors see both.
	if datasetsPublic {
		if code, _ := call("GET", "/api/datasets/"+ds, "", nil); code != 200 {
			t.Fatalf("a visitor cannot open a dataset: %d", code)
		}
		if !has("/api/data/catalog.json", "datasets", ds) || !has("/api/catalog/history?kind=dataset&id="+ds, "items", ds) {
			t.Fatal("the open data or the changes lack a dataset")
		}
		for _, path := range []string{"/api/models/" + model, "/api/data/catalog.json"} {
			_, out := call("GET", path, "", nil)
			if b, _ := json.Marshal(out); !strings.Contains(string(b), `"training":{`) {
				t.Fatalf("a visitor misses training data in %s", path)
			}
		}
		if _, out := call("GET", "/api/counts", "", nil); out["datasets"] == nil {
			t.Fatal("visitors get no count of datasets")
		}
	}
	for _, path := range []string{"/api/datasets", "/api/datasets/" + ds} {
		if datasetsPublic {
			break
		}
		if code, _ := call("GET", path, "", nil); code != 404 {
			t.Fatalf("a visitor opened %s: %d", path, code)
		}
	}
	if !datasetsPublic && (has("/api/data/catalog.json", "datasets", ds) || has("/api/catalog/history", "items", ds) ||
		has("/api/catalog/history?kind=dataset", "items", ds) || has("/api/catalog/history?kind=dataset&id="+ds, "items", ds)) {
		t.Fatal("a visitor sees a dataset in the open data or the changes")
	}
	for _, path := range []string{"/api/models/" + model, "/api/vendors/" + vendor, "/api/catalog", "/api/data/catalog.json", "/api/catalog/history?kind=model&id=" + model, "/api/counts"} {
		if datasetsPublic {
			break
		}
		_, out := call("GET", path, "", nil)
		if b, _ := json.Marshal(out); strings.Contains(string(b), `"training":{`) || strings.Contains(string(b), `"training"]`) || (path == "/api/counts" && out["datasets"] != nil) {
			t.Fatalf("a visitor sees training data or datasets in %s", path)
		}
	}
	// An edit of the training data alone shows as a change only once training data is public.
	training["note"] = "Another note."
	if code, out := put("model", model, m); code != 200 {
		t.Fatalf("change training: %d %v", code, out)
	}
	_, hist := call("GET", "/api/catalog/history?kind=model&id="+model, "", nil)
	wantChanges, wantRevision := 1, 404
	if datasetsPublic {
		wantChanges, wantRevision = 2, 200
	}
	if n := len(hist["items"].([]any)); n != wantChanges {
		t.Fatalf("a visitor sees %d changes of the model, not %d", n, wantChanges)
	}
	var rev string
	_ = srv.db.QueryRow(ctx, `SELECT max(id)::text FROM catalog_revisions WHERE item_id = $1`, model).Scan(&rev)
	if code, _ := call("GET", "/api/catalog/revisions/"+rev, "", nil); code != wantRevision {
		t.Fatalf("a visitor's view of a change of training data: %d, not %d", code, wantRevision)
	}

	// An admin, signed in, sees both, before and after visitors filled the kept answers.
	asAdmin, signOut := adminGet(t, srv, "zz-data-admin")
	defer signOut()
	_, got := asAdmin("/api/datasets/" + ds)
	if trained, _ := got["models"].([]any); len(trained) != 1 || trained[0].(map[string]any)["id"] != model || trained[0].(map[string]any)["basis"] != "alleged" {
		t.Fatalf("models trained on it: %v", got)
	}
	if _, got = asAdmin("/api/models/" + model); got["datasets"].(map[string]any)[ds] != "ZZ Dataset" || got["model"].(map[string]any)["meta"].(map[string]any)["training"] == nil {
		t.Fatalf("the model page lacks its training data: %v", got["datasets"])
	}
	if _, got = asAdmin("/api/counts"); got["datasets"] == nil {
		t.Fatal("an admin gets no count of datasets")
	}
	if _, got = asAdmin("/api/catalog/history?kind=dataset"); len(got["items"].([]any)) == 0 {
		t.Fatal("an admin sees no changes of datasets")
	}
	if code, _ := call("GET", "/api/counts", "", nil); code != 200 {
		t.Fatal(code)
	} else if _, out := call("GET", "/api/counts", "", nil); !datasetsPublic && out["datasets"] != nil {
		t.Fatal("an admin's answer was kept for visitors")
	}
	if code, _ := call("GET", "/api/datasets/zz-no-such-dataset", "", nil); code != 404 {
		t.Fatalf("unknown dataset: %d", code)
	}
	if code, _ := call("DELETE", "/api/admin/catalog/model/"+model, key, map[string]any{}); code != 204 {
		t.Fatalf("delete model: %d", code)
	}
	if code, _ := call("DELETE", "/api/admin/catalog/dataset/"+ds, key, map[string]any{}); code != 204 {
		t.Fatalf("delete dataset: %d", code)
	}
}

// adminGet signs in a new admin and reads the API as them; the second function removes them.
func adminGet(t *testing.T, srv *Server, username string) (func(path string) (int, map[string]any), func()) {
	ctx := context.Background()
	var uid string
	token := randomToken(32)
	if err := srv.db.QueryRow(ctx, `INSERT INTO users (username, webauthn_id, is_admin) VALUES ($1, $2, true) RETURNING id::text`, username, []byte(token)).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	remove := func() { _, _ = srv.db.Exec(ctx, `DELETE FROM users WHERE id = $1`, uid) }
	if _, err := srv.db.Exec(ctx, `INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, now() + interval '1 hour')`, hashToken(token), uid); err != nil {
		remove()
		t.Fatal(err)
	}
	return func(path string) (int, map[string]any) {
		req := httptest.NewRequest("GET", path, nil)
		req.AddCookie(&http.Cookie{Name: sessionCookie, Value: token})
		w := httptest.NewRecorder()
		srv.Handler().ServeHTTP(w, req)
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}, remove
}

// testPapers: a paper names only what the catalog has, is listed once, keeps what it names
// from being deleted, and shows to visitors only when papersPublic, never with a hidden dataset.
func testPapers(t *testing.T, srv *Server, key string, call func(method, path, auth string, body any) (int, map[string]any)) {
	ctx := context.Background()
	const id, twin, vendor, ds = "zz-test-study", "zz-test-study-2", "zz-test-paper-vendor", "zz-test-paper-data"
	defer func() {
		_, _ = srv.db.Exec(ctx, `DELETE FROM papers WHERE id IN ($1, $2)`, id, twin)
		_, _ = srv.db.Exec(ctx, `DELETE FROM datasets WHERE id = $1`, ds)
		_, _ = srv.db.Exec(ctx, `DELETE FROM vendors WHERE id = $1`, vendor)
		_, _ = srv.db.Exec(ctx, `DELETE FROM catalog_revisions WHERE item_id IN ($1, $2, $3, $4)`, id, twin, vendor, ds)
	}()
	put := func(kind, id string, d map[string]any) (int, map[string]any) {
		return call("PUT", "/api/admin/catalog/"+kind+"/"+id, key, map[string]any{"doc": d, "source": "test"})
	}
	const url = "https://example.com/zz-paper"
	p := map[string]any{"id": id, "name": "ZZ Paper", "short": "ZZ", "url": url, "authors": []string{"Zed Zed"}, "published": "2026-12-20",
		"topics": []string{"astrology"}, "summary": "A test paper.", "vendors": []string{vendor}, "datasets": []string{ds}, "verified": "2026-12-22"}
	if code, out := put("paper", id, p); code != 400 {
		t.Fatalf("an unknown topic saved: %d %v", code, out)
	}
	p["topics"] = []string{"evaluation"}
	if code, out := put("paper", id, p); code != 400 {
		t.Fatalf("an unknown vendor and dataset saved: %d %v", code, out)
	}
	if code, out := put("vendor", vendor, map[string]any{"id": vendor, "name": "ZZ Paper Lab"}); code != 200 {
		t.Fatalf("create vendor: %d %v", code, out)
	}
	if code, out := put("dataset", ds, map[string]any{"id": ds, "name": "ZZ Data", "url": url, "publisher": "ZZ", "description": "Test.",
		"used_for": []string{"testing"}, "contents": []string{"ratings"}, "verified": "2026-12-22"}); code != 200 {
		t.Fatalf("create dataset: %d %v", code, out)
	}
	if code, out := put("paper", id, p); code != 200 || out["action"] != "create" {
		t.Fatalf("create paper: %d %v", code, out)
	}
	if code, out := put("paper", twin, map[string]any{"id": twin, "name": "ZZ Twin", "short": "ZZ", "url": url + "/", "authors": []string{"Zed Zed"},
		"published": "2026-12-20", "topics": []string{"tools"}, "summary": "The same paper.", "verified": "2026-12-22"}); code != 400 {
		t.Fatalf("the same paper saved twice: %d %v", code, out)
	}
	for _, x := range []string{"vendor/" + vendor, "dataset/" + ds} {
		if code, _ := call("DELETE", "/api/admin/catalog/"+x, key, map[string]any{}); code != 409 {
			t.Fatalf("deleted %s, which a paper names: %d", x, code)
		}
	}

	// Until papers are public, visitors see no trace of one, before and after an admin looked.
	var rev string
	_ = srv.db.QueryRow(ctx, `SELECT max(id)::text FROM catalog_revisions WHERE item_id = $1`, id).Scan(&rev)
	asAdmin, signOut := adminGet(t, srv, "zz-paper-admin")
	defer signOut()
	visitor := func() {
		t.Helper()
		if papersPublic {
			code, out := call("GET", "/api/papers/"+id, "", nil)
			b, _ := json.Marshal(out)
			if about, _ := out["about"].([]any); code != 200 || len(about) == 0 || (!datasetsPublic && strings.Contains(string(b), ds)) {
				t.Fatalf("a visitor's paper: %d %s", code, b)
			}
			for _, path := range []string{"/api/vendors/" + vendor, "/api/catalog/history?kind=paper&id=" + id, "/api/data/catalog.json"} {
				_, out := call("GET", path, "", nil)
				if b, _ := json.Marshal(out); !strings.Contains(string(b), id) || (!datasetsPublic && strings.Contains(string(b), ds)) {
					t.Fatalf("%s lacks the paper, or shows its hidden dataset", path)
				}
			}
			return
		}
		for _, path := range []string{"/api/papers", "/api/papers/" + id, "/api/catalog/revisions/" + rev} {
			if code, _ := call("GET", path, "", nil); code != 404 {
				t.Fatalf("a visitor opened %s: %d", path, code)
			}
		}
		for _, path := range []string{"/api/vendors/" + vendor, "/api/catalog/history", "/api/catalog/history?kind=paper", "/api/catalog/history?kind=paper&id=" + id, "/api/data/catalog.json", "/api/counts"} {
			_, out := call("GET", path, "", nil)
			b, _ := json.Marshal(out)
			if out == nil || strings.Contains(string(b), id) || (path == "/api/counts" && out["papers"] != nil) || (path == "/api/data/catalog.json" && out["papers"] != nil) {
				t.Fatalf("a visitor sees a paper in %s", path)
			}
		}
	}
	visitor()
	code, got := asAdmin("/api/papers/" + id)
	if about, _ := got["about"].([]any); code != 200 || len(about) != 2 {
		t.Fatalf("what the paper is about: %d %v", code, got)
	}
	if _, got = asAdmin("/api/vendors/" + vendor); len(got["papers"].([]any)) != 1 {
		t.Fatalf("the maker's page lacks the paper: %v", got["papers"])
	}
	if _, got = asAdmin("/api/datasets/" + ds); len(got["papers"].([]any)) != 1 {
		t.Fatalf("the dataset's page lacks the paper: %v", got["papers"])
	}
	if _, got = asAdmin("/api/counts"); got["papers"] == nil {
		t.Fatal("an admin gets no count of papers")
	}
	if _, got = asAdmin("/api/catalog/history?kind=paper"); len(got["items"].([]any)) == 0 {
		t.Fatal("an admin sees no changes of papers")
	}
	visitor()
	// ?added lists what was added, until it is removed.
	added := func() bool {
		_, out := asAdmin("/api/catalog/history?added&kind=paper")
		for _, x := range out["items"].([]any) {
			c := x.(map[string]any)
			if c["action"] != "create" {
				t.Fatalf("?added lists a change that is no addition: %v", c)
			}
			if c["itemId"] == id {
				return true
			}
		}
		return false
	}
	if !added() {
		t.Fatal("?added lacks a new paper")
	}
	if code, _ := call("DELETE", "/api/admin/catalog/paper/"+id, key, map[string]any{}); code != 204 {
		t.Fatalf("delete paper: %d", code)
	}
	if added() {
		t.Fatal("?added lists a removed paper")
	}
}
