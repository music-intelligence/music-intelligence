package server

// End-to-end test of the API against a real database, using a software
// passkey (ES256) in place of a browser authenticator:
// register → sign out → sign in → profile → battle → vote.
// Skipped when DATABASE_URL is not reachable. Cleans up after itself.

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/fxamacker/cbor/v2"
)

const testOrigin = "http://localhost:5173"

var b64 = base64.RawURLEncoding

type softKey struct {
	priv   *ecdsa.PrivateKey
	credID []byte
	count  uint32
}

func rpHash() []byte { h := sha256.Sum256([]byte("localhost")); return h[:] }

func (k *softKey) coseKey() []byte {
	pub := k.priv.PublicKey
	x, y := make([]byte, 32), make([]byte, 32)
	pub.X.FillBytes(x)
	pub.Y.FillBytes(y)
	b, _ := cbor.Marshal(map[int]any{1: 2, 3: -7, -1: 1, -2: x, -3: y})
	return b
}

func clientData(typ, challenge string) []byte {
	b, _ := json.Marshal(map[string]any{"type": typ, "challenge": challenge, "origin": testOrigin, "crossOrigin": false})
	return b
}

func (k *softKey) attestation(challenge string) map[string]any {
	auth := append([]byte{}, rpHash()...)
	auth = append(auth, 0x01|0x04|0x40) // UP | UV | AT
	auth = binary.BigEndian.AppendUint32(auth, 0)
	auth = append(auth, make([]byte, 16)...) // AAGUID
	auth = binary.BigEndian.AppendUint16(auth, uint16(len(k.credID)))
	auth = append(auth, k.credID...)
	auth = append(auth, k.coseKey()...)
	att, _ := cbor.Marshal(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": auth})
	return map[string]any{
		"id": b64.EncodeToString(k.credID), "rawId": b64.EncodeToString(k.credID), "type": "public-key",
		"response": map[string]any{
			"clientDataJSON":    b64.EncodeToString(clientData("webauthn.create", challenge)),
			"attestationObject": b64.EncodeToString(att),
			"transports":        []string{"internal"},
		},
		"clientExtensionResults": map[string]any{}, "authenticatorAttachment": "platform",
	}
}

func (k *softKey) assertion(challenge string, userHandle []byte) map[string]any {
	k.count++
	auth := append([]byte{}, rpHash()...)
	auth = append(auth, 0x01|0x04)
	auth = binary.BigEndian.AppendUint32(auth, k.count)
	cd := clientData("webauthn.get", challenge)
	cdh := sha256.Sum256(cd)
	digest := sha256.Sum256(append(append([]byte{}, auth...), cdh[:]...))
	sig, _ := ecdsa.SignASN1(rand.Reader, k.priv, digest[:])
	return map[string]any{
		"id": b64.EncodeToString(k.credID), "rawId": b64.EncodeToString(k.credID), "type": "public-key",
		"response": map[string]any{
			"clientDataJSON":    b64.EncodeToString(cd),
			"authenticatorData": b64.EncodeToString(auth),
			"signature":         b64.EncodeToString(sig),
			"userHandle":        b64.EncodeToString(userHandle),
		},
		"clientExtensionResults": map[string]any{}, "authenticatorAttachment": "platform",
	}
}

type client struct {
	t    *testing.T
	base string
	http *http.Client
	key  string // API key, sent as a bearer token
}

func (c *client) do(method, path string, body any, out any) int {
	c.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, c.base+path, r)
	req.Header.Set("Origin", testOrigin)
	if c.key != "" {
		req.Header.Set("Authorization", "Bearer "+c.key)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			c.t.Fatalf("%s %s: %v: %s", method, path, err, data)
		}
	}
	if res.StatusCode >= 400 {
		c.t.Logf("%s %s → %d %s", method, path, res.StatusCode, data)
	}
	return res.StatusCode
}

func TestPasskeyFlow(t *testing.T) {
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

	username := fmt.Sprintf("test-%d", time.Now().UnixNano()%1_000_000_000)
	defer func() {
		_, _ = srv.db.Exec(ctx, `DELETE FROM battles WHERE user_id IN (SELECT id FROM users WHERE username = $1)`, username)
		_, _ = srv.db.Exec(ctx, `DELETE FROM users WHERE username = $1`, username)
	}()

	// Username rules.
	var avail struct {
		Available bool   `json:"available"`
		Reason    string `json:"reason"`
	}
	c.do("GET", "/api/usernames/Admin", nil, &avail)
	if avail.Available {
		t.Fatal("reserved username reported as available")
	}
	c.do("GET", "/api/usernames/"+username, nil, &avail)
	if !avail.Available {
		t.Fatalf("fresh username unavailable: %s", avail.Reason)
	}

	// Register.
	priv, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	key := &softKey{priv: priv, credID: make([]byte, 32)}
	_, _ = rand.Read(key.credID)
	var reg struct {
		Challenge string `json:"challenge"`
		User      struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	if code := c.do("POST", "/api/auth/register/begin", map[string]string{"username": username}, &reg); code != 200 {
		t.Fatalf("register begin: %d", code)
	}
	if code := c.do("POST", "/api/auth/register/finish", key.attestation(reg.Challenge), nil); code != 201 {
		t.Fatalf("register finish: %d", code)
	}
	userHandle, _ := b64.DecodeString(reg.User.ID)

	// Same username again must fail.
	if code := c.do("POST", "/api/auth/register/begin", map[string]string{"username": username}, nil); code != 409 {
		t.Fatalf("duplicate username: want 409, got %d", code)
	}

	// Signed in after registration; sign out; signed out.
	var me Me
	if code := c.do("GET", "/api/me", nil, &me); code != 200 || me.Username != username {
		t.Fatalf("me after register: %d %+v", code, me)
	}
	c.do("POST", "/api/auth/logout", nil, nil)
	if code := c.do("GET", "/api/me", nil, nil); code != 401 {
		t.Fatalf("me after logout: want 401, got %d", code)
	}

	// Sign in with the passkey (discoverable).
	var login struct {
		Challenge string `json:"challenge"`
	}
	c.do("POST", "/api/auth/login/begin", map[string]string{}, &login)
	if code := c.do("POST", "/api/auth/login/finish", key.assertion(login.Challenge, userHandle), nil); code != 200 {
		t.Fatalf("login finish: %d", code)
	}
	// A replayed assertion (same sign count) must not log in again.
	c.do("POST", "/api/auth/login/begin", map[string]string{}, &login)
	key.count--
	if code := c.do("POST", "/api/auth/login/finish", key.assertion(login.Challenge, userHandle), nil); code != 401 {
		t.Fatalf("counter regression: want 401, got %d", code)
	}
	key.count++

	// Profile.
	if code := c.do("PATCH", "/api/me", map[string]string{"bio": "  Listens to techno.  "}, &me); code != 200 || me.Bio != "Listens to techno." {
		t.Fatalf("update bio: %d %+v", code, me)
	}
	long := bytes.Repeat([]byte("x"), 501)
	if code := c.do("PATCH", "/api/me", map[string]string{"bio": string(long)}, nil); code != 400 {
		t.Fatalf("long bio: want 400, got %d", code)
	}

	// Foreign origin is rejected.
	req, _ := http.NewRequest("PATCH", ts.URL+"/api/me", bytes.NewReader([]byte(`{"bio":"x"}`)))
	req.Header.Set("Origin", "https://evil.example")
	res, _ := c.http.Do(req)
	if res.StatusCode != 403 {
		t.Fatalf("foreign origin: want 403, got %d", res.StatusCode)
	}
	res.Body.Close()

	// Battle and vote in a temporary experiment of its own, so real leaderboards
	// never see test votes: two systems, two briefs, one placeholder output each.
	exp := "test-" + username
	var task string
	var systems, briefs []string
	_ = srv.db.QueryRow(ctx, `SELECT id FROM tasks ORDER BY id LIMIT 1`).Scan(&task)
	_ = srv.db.QueryRow(ctx, `SELECT coalesce(array_agg(id), '{}') FROM (SELECT id FROM systems ORDER BY id LIMIT 2) s`).Scan(&systems)
	_ = srv.db.QueryRow(ctx, `SELECT coalesce(array_agg(id), '{}') FROM (SELECT id FROM briefs ORDER BY id LIMIT 2) b`).Scan(&briefs)
	if task == "" || len(systems) < 2 || len(briefs) < 2 {
		t.Log("no task, systems or briefs in the database; skipping battle checks (run `make sync`)")
		return
	}
	defer func() {
		for _, q := range []string{
			`DELETE FROM jobs WHERE payload->>'experiment' = $1`, `DELETE FROM battles WHERE experiment_id = $1`,
			`DELETE FROM outputs WHERE experiment_id = $1`, `DELETE FROM leaderboards WHERE experiment_id = $1`,
			`DELETE FROM experiments WHERE id = $1`,
		} {
			_, _ = srv.db.Exec(ctx, q, exp)
		}
	}()
	if _, err := srv.db.Exec(ctx, `INSERT INTO experiments (id, task_id, status, systems) VALUES ($1, $2, 'active', $3)`, exp, task, systems); err != nil {
		t.Fatal(err)
	}
	for _, sys := range systems {
		for _, br := range briefs {
			if _, err := srv.db.Exec(ctx, `INSERT INTO outputs (experiment_id, system_id, brief_id, take, source_sha256, audio_key, duration_s)
				VALUES ($1, $2, $3, 1, 'test', 'test/none.m4a', 20)`, exp, sys, br); err != nil {
				t.Fatal(err)
			}
		}
	}
	var bt battleResp
	// The community rules come first: no battle before agreeing.
	if code := c.do("POST", "/api/battles", map[string]string{"experiment": exp}, nil); code != 403 {
		t.Fatalf("battle before the rules: want 403, got %d", code)
	}
	if code := c.do("POST", "/api/me/rules", map[string]int{"version": rulesVersion + 1}, nil); code != 409 {
		t.Fatalf("old rules: want 409, got %d", code)
	}
	// A judge who agreed to an earlier version is asked again, and told what is new.
	if _, err := srv.db.Exec(ctx, `INSERT INTO rule_acceptances (user_id, version) SELECT id, $2 FROM users WHERE username = $1`,
		username, rulesVersion-1); err != nil {
		t.Fatal(err)
	}
	var older Me
	if c.do("GET", "/api/me", nil, &older); older.RulesAccepted || older.RulesAgreed != rulesVersion-1 {
		t.Fatalf("after agreeing to an older version: accepted %v, agreed %d", older.RulesAccepted, older.RulesAgreed)
	}
	if code := c.do("POST", "/api/battles", map[string]string{"experiment": exp}, nil); code != 403 {
		t.Fatalf("battle under older rules: want 403, got %d", code)
	}
	var shown struct {
		Version int    `json:"version"`
		Changes string `json:"changes"`
		Data    rule   `json:"data"`
	}
	if c.do("GET", "/api/rules", nil, &shown); shown.Version != rulesVersion || shown.Changes == "" || shown.Data.Text == "" {
		t.Fatalf("rules: %+v", shown)
	}
	var agreed Me
	if code := c.do("POST", "/api/me/rules", map[string]int{"version": rulesVersion}, &agreed); code != 200 || !agreed.RulesAccepted || agreed.RulesAgreed != rulesVersion {
		t.Fatalf("agree to rules: %d %+v", code, agreed.RulesAgreed)
	}
	if code := c.do("POST", "/api/battles", map[string]string{"experiment": exp}, &bt); code != 201 {
		t.Fatalf("battle: %d", code)
	}
	var again battleResp
	c.do("POST", "/api/battles", map[string]string{"experiment": exp}, &again)
	if again.ID != bt.ID {
		t.Fatal("an unanswered battle must be returned again")
	}
	need := bt.Protocol.Rules.RequireListenSeconds
	if code := c.do("POST", "/api/battles/"+bt.ID+"/vote", map[string]any{"choice": "a", "listenA": need - 1, "listenB": need}, nil); code != 400 {
		t.Fatalf("vote without listening: want 400, got %d", code)
	}
	if bt.Protocol.Secondary != nil {
		if code := c.do("POST", "/api/battles/"+bt.ID+"/vote", map[string]any{"choice": "a", "listenA": need, "listenB": need}, nil); code != 400 {
			t.Fatalf("vote without the adherence answer: want 400, got %d", code)
		}
	}
	if u := bt.Protocol.Rules.UnlistenableListenSeconds; u != nil {
		// A side marked unlistenable cannot win, and must have been played a little.
		if code := c.do("POST", "/api/battles/"+bt.ID+"/vote", map[string]any{"choice": "a", "adherence": "b", "unlistenable": "a", "listenA": *u, "listenB": 0}, nil); code != 400 {
			t.Fatalf("unlistenable side winning: want 400, got %d", code)
		}
		if code := c.do("POST", "/api/battles/"+bt.ID+"/vote", map[string]any{"choice": "b", "adherence": "b", "unlistenable": "a", "listenA": *u - 1, "listenB": 0}, nil); code != 400 {
			t.Fatalf("unlistenable without playing it: want 400, got %d", code)
		}
	}
	// A reason outside the protocol's list is refused; a listed one is kept, spelled as the protocol does.
	if code := c.do("POST", "/api/battles/"+bt.ID+"/vote", map[string]any{"choice": "a", "adherence": "b", "reasons": []string{"Groove", "bogus"}, "listenA": need, "listenB": need}, nil); code != 400 {
		t.Fatalf("unknown reason: want 400, got %d", code)
	}
	var rev map[string]any
	if code := c.do("POST", "/api/battles/"+bt.ID+"/vote", map[string]any{"choice": "a", "adherence": "b", "reasons": []string{"groove"}, "listenA": need, "listenB": need}, &rev); code != 200 {
		t.Fatalf("vote: %d", code)
	}
	side := func(k string) string { m, _ := rev[k].(map[string]any); id, _ := m["id"].(string); return id }
	if side("a") == "" || side("a") == side("b") {
		t.Fatalf("bad reveal: %+v", rev)
	}
	if code := c.do("POST", "/api/battles/"+bt.ID+"/vote", map[string]any{"choice": "b", "adherence": "a", "listenA": need, "listenB": need}, nil); code != 409 {
		t.Fatalf("double vote: want 409, got %d", code)
	}
	var reasons []string
	_ = srv.db.QueryRow(ctx, `SELECT reasons FROM battles WHERE id = $1`, bt.ID).Scan(&reasons)
	if len(reasons) != 1 || reasons[0] != "Groove" {
		t.Fatalf("reasons not kept as the protocol spells them: %v", reasons)
	}

	// One-time sign-in link: signs in once, then is spent.
	linkTok := "test-link-" + username
	if _, err := srv.db.Exec(ctx, `INSERT INTO login_links (token_hash, user_id, expires_at)
		SELECT $1, id, now() + interval '5 minutes' FROM users WHERE username = $2`, hashToken(linkTok), username); err != nil {
		t.Fatal(err)
	}
	jar2, _ := cookiejar.New(nil)
	noRedirect := &http.Client{Jar: jar2, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err = noRedirect.Get(ts.URL + "/api/auth/link/" + linkTok)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 303 || res.Header.Get("Location") != "/settings?link=1" {
		t.Fatalf("login link: %d %s", res.StatusCode, res.Header.Get("Location"))
	}
	linked := &client{t: t, base: ts.URL, http: &http.Client{Jar: jar2}}
	var lm Me
	if code := linked.do("GET", "/api/me", nil, &lm); code != 200 || lm.Username != username {
		t.Fatalf("signed in by link: %d %+v", code, lm)
	}
	res, _ = noRedirect.Get(ts.URL + "/api/auth/link/" + linkTok)
	res.Body.Close()
	if res.Header.Get("Location") != "/signin?link=expired" {
		t.Fatalf("a spent link must not sign in again: %s", res.Header.Get("Location"))
	}

	// AI judges: an editor creates a service account and gets its key once; the
	// key deals and votes like a session, needs a written reason instead of
	// listen time, never opens editor pages, and stops working when revoked.
	if code := c.do("GET", "/api/admin/users", nil, nil); code != 403 {
		t.Fatalf("users page for a non-editor: want 403, got %d", code)
	}
	_, _ = srv.db.Exec(ctx, `UPDATE users SET is_admin = true WHERE username = $1`, username)
	service := fmt.Sprintf("test-gpt-%d.5", time.Now().UnixNano()%1_000_000)
	defer func() {
		_, _ = srv.db.Exec(ctx, `DELETE FROM battles WHERE user_id IN (SELECT id FROM users WHERE username = $1)`, service)
		_, _ = srv.db.Exec(ctx, `DELETE FROM users WHERE username = $1`, service)
	}()
	if code := c.do("POST", "/api/admin/users", map[string]string{"username": "Bad Name"}, nil); code != 400 {
		t.Fatalf("bad service name: want 400, got %d", code)
	}
	var made struct {
		ID      string `json:"id"`
		Key     string `json:"key"`
		KeyInfo struct {
			ID string `json:"id"`
		} `json:"keyInfo"`
	}
	if code := c.do("POST", "/api/admin/users", map[string]string{"username": "@" + service, "note": "test judge"}, &made); code != 201 || made.Key == "" {
		t.Fatalf("create service account: %d", code)
	}
	if code := c.do("POST", "/api/admin/users", map[string]string{"username": service}, nil); code != 409 {
		t.Fatalf("duplicate service name: want 409, got %d", code)
	}
	ai := &client{t: t, base: ts.URL, http: &http.Client{}, key: made.Key}
	var aiMe Me
	if code := ai.do("GET", "/api/me", nil, &aiMe); code != 200 || aiMe.Username != service || aiMe.Kind != "service" || aiMe.Admin {
		t.Fatalf("me with a key: %d %+v", code, aiMe)
	}
	if code := ai.do("GET", "/api/admin/users", nil, nil); code != 403 {
		t.Fatalf("a key must never open editor pages: want 403, got %d", code)
	}
	var abt battleResp
	if code := ai.do("POST", "/api/battles", map[string]string{"experiment": exp}, &abt); code != 201 {
		t.Fatalf("battle with a key: %d", code)
	}
	if code := ai.do("POST", "/api/battles/"+abt.ID+"/vote", map[string]any{"choice": "b", "adherence": "b"}, nil); code != 400 {
		t.Fatalf("AI vote without a comment: want 400, got %d", code)
	}
	if code := ai.do("POST", "/api/battles/"+abt.ID+"/vote", map[string]any{"choice": "b", "adherence": "b", "comment": "B has a clearer vocal and a real chorus."}, nil); code != 200 {
		t.Fatalf("AI vote with a comment and no listen time: %d", code)
	}
	var stored string
	_ = srv.db.QueryRow(ctx, `SELECT coalesce(comment, '') FROM battles WHERE id = $1`, abt.ID).Scan(&stored)
	if stored != "B has a clearer vocal and a real chorus." {
		t.Fatalf("comment not stored: %q", stored)
	}
	// Every battle has a public page: once it is voted on, everyone sees the songs,
	// the verdict and which systems made them.
	pub := &client{t: t, base: ts.URL, http: &http.Client{}}
	var pb struct {
		ID     string          `json:"id"`
		Status string          `json:"status"`
		User   string          `json:"user"`
		Mine   bool            `json:"mine"`
		Battle *battleResp     `json:"battle"`
		Reveal json.RawMessage `json:"reveal"`
	}
	if code := pub.do("GET", "/api/battles/"+strings.ReplaceAll(abt.ID, "-", ""), nil, &pb); code != 200 {
		t.Fatalf("public battle: %d", code)
	}
	if pb.Status != "voted" || pb.User != service || pb.Mine || pb.Battle == nil || string(pb.Reveal) == "null" {
		t.Fatalf("public battle view: %+v reveal=%s", pb, pb.Reveal)
	}
	if code := ai.do("GET", "/api/battles/"+abt.ID, nil, &pb); code != 200 || !pb.Mine || string(pb.Reveal) == "null" {
		t.Fatalf("own battle view: %d %+v", code, pb)
	}
	if code := pub.do("GET", "/api/battles/not-a-battle", nil, nil); code != 404 {
		t.Fatalf("bad battle id: want 404, got %d", code)
	}
	var ab adminBattle
	if code := c.do("GET", "/api/admin/battles/"+pb.ID, nil, &ab); code != 200 || ab.Comment == nil {
		t.Fatalf("editor battle page: %d %+v", code, ab)
	}
	if code := pub.do("GET", "/api/admin/battles/"+pb.ID, nil, nil); code != 401 {
		t.Fatalf("editor battle page signed out: want 401, got %d", code)
	}

	if code := c.do("DELETE", "/api/admin/keys/"+made.KeyInfo.ID, nil, nil); code != 204 {
		t.Fatalf("revoke: %d", code)
	}
	if code := ai.do("GET", "/api/me", nil, nil); code != 401 {
		t.Fatalf("revoked key: want 401, got %d", code)
	}

	// Only open weights: never a pair with a system that is not open-weight.
	if code := c.do("POST", "/api/battles", map[string]string{"experiment": exp, "weights": "closed"}, nil); code != 400 {
		t.Fatalf("unknown weights filter: want 400, got %d", code)
	}
	var open int
	_ = srv.db.QueryRow(ctx, `SELECT count(*) FROM systems WHERE id = ANY($1) AND weights = 'open'`, systems).Scan(&open)
	var ob battleResp
	code := c.do("POST", "/api/battles", map[string]string{"experiment": exp, "weights": "open"}, &ob)
	if open < 2 && code != 404 {
		t.Fatalf("open-weight battle with %d open systems: want 404, got %d", open, code)
	}
	if open == 2 && code != 201 {
		t.Fatalf("open-weight battle: want 201, got %d", code)
	}
	if code == 201 {
		var deal string
		_ = srv.db.QueryRow(ctx, `SELECT deal->>'weights' FROM battles WHERE id = $1`, ob.ID).Scan(&deal)
		if deal != "open" {
			t.Errorf("an open-only battle should record weights open, got %q", deal)
		}
	}

	// A second experiment with two open-weight systems and one that is not: an
	// open-only listener gets exactly the one open pair, then nothing.
	var mixed []string
	_ = srv.db.QueryRow(ctx, `SELECT coalesce(array_agg(id), '{}') FROM (
		(SELECT id FROM systems WHERE weights = 'open' ORDER BY id LIMIT 2)
		UNION ALL (SELECT id FROM systems WHERE weights <> 'open' ORDER BY id LIMIT 1)) s`).Scan(&mixed)
	if len(mixed) < 3 {
		t.Log("fewer than two open-weight systems; skipping the open-only checks")
		return
	}
	exp2 := exp + "-open"
	defer func() {
		for _, q := range []string{`DELETE FROM battles WHERE experiment_id = $1`, `DELETE FROM outputs WHERE experiment_id = $1`, `DELETE FROM experiments WHERE id = $1`} {
			_, _ = srv.db.Exec(ctx, q, exp2)
		}
	}()
	if _, err := srv.db.Exec(ctx, `INSERT INTO experiments (id, task_id, status, systems) VALUES ($1, $2, 'active', $3)`, exp2, task, mixed); err != nil {
		t.Fatal(err)
	}
	for _, sys := range mixed {
		if _, err := srv.db.Exec(ctx, `INSERT INTO outputs (experiment_id, system_id, brief_id, take, source_sha256, audio_key, duration_s)
			VALUES ($1, $2, $3, 1, 'test', 'test/none.m4a', 20)`, exp2, sys, briefs[0]); err != nil {
			t.Fatal(err)
		}
	}
	var mb battleResp
	if code := c.do("POST", "/api/battles", map[string]string{"experiment": exp2, "weights": "open"}, &mb); code != 201 {
		t.Fatalf("open-only battle: want 201, got %d", code)
	}
	var closedSides int
	_ = srv.db.QueryRow(ctx, `SELECT count(*) FROM battles b JOIN outputs o ON o.id IN (b.output_a, b.output_b)
		JOIN systems s ON s.id = o.system_id WHERE b.id = $1 AND s.weights <> 'open'`, mb.ID).Scan(&closedSides)
	if closedSides != 0 {
		t.Fatalf("open-only battle has %d side(s) that are not open-weight", closedSides)
	}
	if code := c.do("POST", "/api/battles/"+mb.ID+"/skip", nil, nil); code != 204 && code != 200 {
		t.Fatalf("skip: %d", code)
	}
	if code := c.do("POST", "/api/battles", map[string]string{"experiment": exp2, "weights": "open"}, nil); code != 404 {
		t.Fatalf("open pairs used up: want 404, got %d", code)
	}
	if code := c.do("POST", "/api/battles", map[string]string{"experiment": exp2}, nil); code != 201 {
		t.Fatalf("everything still has pairs with the other system: want 201, got %d", code)
	}

	// Put back vs skip, in an experiment with exactly one pair: a put-back pair
	// is dealt again (as a new battle), a skipped one never.
	exp3 := exp + "-one"
	defer func() {
		for _, q := range []string{`DELETE FROM battles WHERE experiment_id = $1`, `DELETE FROM outputs WHERE experiment_id = $1`, `DELETE FROM experiments WHERE id = $1`} {
			_, _ = srv.db.Exec(ctx, q, exp3)
		}
	}()
	if _, err := srv.db.Exec(ctx, `INSERT INTO experiments (id, task_id, status, systems) VALUES ($1, $2, 'active', $3)`, exp3, task, systems); err != nil {
		t.Fatal(err)
	}
	for _, sys := range systems {
		if _, err := srv.db.Exec(ctx, `INSERT INTO outputs (experiment_id, system_id, brief_id, take, source_sha256, audio_key, duration_s)
			VALUES ($1, $2, $3, 1, 'test', 'test/none.m4a', 20)`, exp3, sys, briefs[0]); err != nil {
			t.Fatal(err)
		}
	}
	var first, second battleResp
	if code := c.do("POST", "/api/battles", map[string]string{"experiment": exp3}, &first); code != 201 {
		t.Fatalf("one-pair battle: want 201, got %d", code)
	}
	if code := c.do("POST", "/api/battles/"+first.ID+"/put-back", nil, nil); code != 204 {
		t.Fatalf("put back: want 204, got %d", code)
	}
	if code := c.do("POST", "/api/battles/"+first.ID+"/vote", map[string]any{"choice": "a", "listenA": need, "listenB": need}, nil); code != 409 {
		t.Fatalf("vote on a put-back battle: want 409, got %d", code)
	}
	if code := c.do("POST", "/api/battles", map[string]string{"experiment": exp3}, &second); code != 201 {
		t.Fatalf("a put-back pair must be dealt again: want 201, got %d", code)
	}
	if second.ID == first.ID {
		t.Fatal("the put-back battle itself must not come back; a new battle for the pair must")
	}
	if code := c.do("POST", "/api/battles/"+second.ID+"/skip", nil, nil); code != 204 {
		t.Fatalf("skip: want 204, got %d", code)
	}
	if code := c.do("POST", "/api/battles", map[string]string{"experiment": exp3}, nil); code != 404 {
		t.Fatalf("a skipped pair must never come back: want 404, got %d", code)
	}
}

// Me mirrors publicUser for decoding.
type Me = publicUser
