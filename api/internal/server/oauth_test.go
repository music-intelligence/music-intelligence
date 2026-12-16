package server

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestOAuthMCP: a chat app discovers OAuth from the MCP endpoint, registers,
// a signed-in person approves it as themselves (an editor may pick an AI judge),
// and the app votes through MCP with the token, which opens nothing else.
func TestOAuthMCP(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://mib@localhost:54329/mib?sslmode=disable"
	}
	ctx := context.Background()
	media := t.TempDir()
	srv, err := New(ctx, Config{
		DatabaseURL: dbURL, MediaDir: media, RPID: "localhost", RPName: "Music Intelligence test",
		Origins: []string{testOrigin}, SessionTTL: time.Hour,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Skipf("database not available: %v", err)
	}
	defer srv.Close()
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	var task string
	var systems, briefs []string
	_ = srv.db.QueryRow(ctx, `SELECT id FROM tasks ORDER BY id LIMIT 1`).Scan(&task)
	_ = srv.db.QueryRow(ctx, `SELECT coalesce(array_agg(id), '{}') FROM (SELECT id FROM systems ORDER BY id LIMIT 2) s`).Scan(&systems)
	_ = srv.db.QueryRow(ctx, `SELECT coalesce(array_agg(id), '{}') FROM (SELECT id FROM briefs ORDER BY id LIMIT 1) b`).Scan(&briefs)
	if task == "" || len(systems) < 2 || len(briefs) < 1 {
		t.Skip("no task, systems or briefs in the database (run `make sync`)")
	}

	n := time.Now().UnixNano() % 1_000_000_000
	person, judge := fmt.Sprintf("test-oa-%d", n), fmt.Sprintf("test-oaj-%d", n)
	exp := "test-" + person
	var clientID string
	defer func() {
		for _, q := range []string{
			`DELETE FROM jobs WHERE payload->>'experiment' = $1`, `DELETE FROM battles WHERE experiment_id = $1`,
			`DELETE FROM outputs WHERE experiment_id = $1`, `DELETE FROM leaderboards WHERE experiment_id = $1`,
			`DELETE FROM experiments WHERE id = $1`,
		} {
			_, _ = srv.db.Exec(ctx, q, exp)
		}
		_, _ = srv.db.Exec(ctx, `DELETE FROM oauth_clients WHERE id = $1`, clientID)
		_, _ = srv.db.Exec(ctx, `DELETE FROM users WHERE username IN ($1, $2)`, person, judge)
	}()
	var personID, judgeID string
	if err := srv.db.QueryRow(ctx, `INSERT INTO users (username, webauthn_id, kind) VALUES ($1, decode(md5($1), 'hex'), 'person') RETURNING id::text`, person).Scan(&personID); err != nil {
		t.Fatal(err)
	}
	if err := srv.db.QueryRow(ctx, `INSERT INTO users (username, webauthn_id, kind) VALUES ($1, decode(md5($1), 'hex'), 'service') RETURNING id::text`, judge).Scan(&judgeID); err != nil {
		t.Fatal(err)
	}
	if _, err := srv.db.Exec(ctx, `INSERT INTO experiments (id, task_id, status, systems) VALUES ($1, $2, 'active', $3)`, exp, task, systems); err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(filepath.Join(media, "test"), 0o755)
	for i, sys := range systems {
		k := fmt.Sprintf("test/%s-%d.m4a", person, i)
		_ = os.WriteFile(filepath.Join(media, k), []byte("song"), 0o644)
		if _, err := srv.db.Exec(ctx, `INSERT INTO outputs (experiment_id, system_id, brief_id, take, source_sha256, audio_key, duration_s)
			VALUES ($1, $2, $3, 1, 'test', $4, 20)`, exp, sys, briefs[0], k); err != nil {
			t.Fatal(err)
		}
	}

	// The person signs in on the site (a one-time link stands in for the passkey).
	jar, _ := cookiejar.New(nil)
	browser := &client{t: t, base: ts.URL, http: &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	link := "test-link-" + person
	if _, err := srv.db.Exec(ctx, `INSERT INTO login_links (token_hash, user_id, expires_at) VALUES ($1, $2, now() + interval '5 minutes')`, hashToken(link), personID); err != nil {
		t.Fatal(err)
	}
	if res, err := browser.http.Get(ts.URL + "/api/auth/link/" + link); err != nil || res.StatusCode != 303 {
		t.Fatalf("sign in: %v", err)
	}

	mcp := func(token, method string, params any) (int, http.Header, map[string]any) {
		body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
		req, _ := http.NewRequest("POST", ts.URL+"/api/mcp", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, res.Header, out
	}
	tool := func(token, name string, args map[string]any) map[string]any {
		code, _, out := mcp(token, "tools/call", map[string]any{"name": name, "arguments": args})
		res, _ := out["result"].(map[string]any)
		if code != 200 || res == nil || res["isError"] == true {
			t.Fatalf("%s: %d %v", name, code, out)
		}
		m, _ := res["structuredContent"].(map[string]any)
		return m
	}
	getJSON := func(path string) map[string]any {
		res, err := http.Get(ts.URL + path)
		if err != nil || res.StatusCode != 200 {
			t.Fatalf("GET %s: %v %v", path, err, res)
		}
		defer res.Body.Close()
		var m map[string]any
		_ = json.NewDecoder(res.Body).Decode(&m)
		return m
	}

	// 1. Discovery, starting from the MCP endpoint's 401.
	code, h, _ := mcp("", "initialize", map[string]any{"protocolVersion": "2025-06-18"})
	if code != 401 || !strings.Contains(h.Get("WWW-Authenticate"), `resource_metadata="`+testOrigin+"/.well-known/oauth-protected-resource/api/mcp") {
		t.Fatalf("401 without token: %d %q", code, h.Get("WWW-Authenticate"))
	}
	if prm := getJSON("/api/well-known/oauth-protected-resource/api/mcp"); prm["resource"] != testOrigin+"/api/mcp" {
		t.Fatalf("protected resource: %v", prm)
	}
	as := getJSON("/api/well-known/oauth-authorization-server")
	if as["token_endpoint"] != testOrigin+"/api/oauth/token" || as["authorization_endpoint"] != testOrigin+"/oauth/authorize" {
		t.Fatalf("authorization server: %v", as)
	}

	// 2. Registration, from another origin (the app's server).
	redirect := "https://chatgpt.com/connector_platform_oauth_redirect"
	reg, _ := json.Marshal(map[string]any{"redirect_uris": []string{redirect}, "client_name": "ChatGPT"})
	req, _ := http.NewRequest("POST", ts.URL+"/api/oauth/register", bytes.NewReader(reg))
	req.Header.Set("Origin", "https://chatgpt.com")
	res, err := http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != 201 {
		t.Fatalf("register: %v %v", err, res)
	}
	var registered struct {
		ClientID string `json:"client_id"`
	}
	_ = json.NewDecoder(res.Body).Decode(&registered)
	clientID = registered.ClientID
	if bad, _ := json.Marshal(map[string]any{"redirect_uris": []string{"http://evil.example/cb"}}); true {
		if res, _ := http.Post(ts.URL+"/api/oauth/register", "application/json", bytes.NewReader(bad)); res.StatusCode != 400 {
			t.Fatalf("plain-http redirect: want 400, got %d", res.StatusCode)
		}
	}

	// 3. Consent: a person may only connect as themselves; an editor also as an AI judge.
	verifier := randomToken(48)
	sum := sha256.Sum256([]byte(verifier))
	params := map[string]string{"client_id": clientID, "redirect_uri": redirect, "response_type": "code", "state": "s123",
		"scope": "battles", "code_challenge": base64.RawURLEncoding.EncodeToString(sum[:]), "code_challenge_method": "S256",
		"resource": testOrigin + "/api/mcp"}
	q := url.Values{}
	for k, v := range params {
		q.Set(k, v)
	}
	var info struct {
		Client   map[string]string `json:"client"`
		Accounts []oauthAccount    `json:"accounts"`
	}
	if code := browser.do("GET", "/api/oauth/authorize?"+q.Encode(), nil, &info); code != 200 || info.Client["name"] != "ChatGPT" ||
		info.Client["redirectHost"] != "chatgpt.com" || len(info.Accounts) != 1 || info.Accounts[0].Username != person {
		t.Fatalf("authorize info: %d %+v", code, info)
	}
	decide := map[string]any{}
	for k, v := range params {
		decide[k] = v
	}
	decide["account"] = judgeID
	if code := browser.do("POST", "/api/oauth/authorize", decide, nil); code != 403 {
		t.Fatalf("a person picking an AI judge: want 403, got %d", code)
	}
	if code := (&client{t: t, base: ts.URL, http: http.DefaultClient}).do("POST", "/api/oauth/authorize", decide, nil); code != 401 {
		t.Fatalf("approve signed out: want 401, got %d", code)
	}
	decide["account"] = personID
	var out struct {
		Redirect string `json:"redirect"`
	}
	if code := browser.do("POST", "/api/oauth/authorize", decide, &out); code != 200 {
		t.Fatalf("approve: %d", code)
	}
	back, _ := url.Parse(out.Redirect)
	authCode := back.Query().Get("code")
	if !strings.HasPrefix(out.Redirect, redirect+"?") || back.Query().Get("state") != "s123" || authCode == "" {
		t.Fatalf("redirect: %s", out.Redirect)
	}

	// 4. Tokens: PKCE checked, codes single-use.
	token := func(form url.Values) (int, map[string]any) {
		res, err := http.PostForm(ts.URL+"/api/oauth/token", form)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var m map[string]any
		_ = json.NewDecoder(res.Body).Decode(&m)
		return res.StatusCode, m
	}
	exchange := url.Values{"grant_type": {"authorization_code"}, "code": {authCode}, "client_id": {clientID}, "redirect_uri": {redirect}, "code_verifier": {verifier}}
	code, tok := token(exchange)
	access, _ := tok["access_token"].(string)
	refresh, _ := tok["refresh_token"].(string)
	if code != 200 || !strings.HasPrefix(access, oauthAccessPrefix) || refresh == "" {
		t.Fatalf("token: %d %v", code, tok)
	}
	if code, m := token(exchange); code != 400 || m["error"] != "invalid_grant" {
		t.Fatalf("code reused: %d %v", code, m)
	}

	// 5. MCP as the person: votes without the player's listen times, marked via mcp.
	if who := tool(access, "whoami", nil); who["account"] != person || who["kind"] != "person" {
		t.Fatalf("whoami: %v", who)
	}
	b := tool(access, "next_battle", map[string]any{"experiment": exp})
	id, _ := b["battle_id"].(string)
	vote := map[string]any{"battle_id": id, "choice": "b", "comment": "B's vocal is clearer and it follows the lyrics."}
	if b["secondary"] != nil {
		vote["adherence"] = "b"
	}
	tool(access, "vote", vote)
	var via string
	_ = srv.db.QueryRow(ctx, `SELECT coalesce(via, '') FROM battles WHERE experiment_id = $1 AND voted_at IS NOT NULL`, exp).Scan(&via)
	if via != "mcp" {
		t.Fatalf("vote via: %q", via)
	}
	// The token opens MCP only.
	if code := (&client{t: t, base: ts.URL, http: http.DefaultClient, key: access}).do("GET", "/api/me", nil, nil); code != 401 {
		t.Fatalf("token on the REST API: want 401, got %d", code)
	}

	// 6. Refresh rotates: the old pair stops working.
	code, tok = token(url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refresh}, "client_id": {clientID}})
	access2, _ := tok["access_token"].(string)
	if code != 200 || access2 == "" || access2 == access {
		t.Fatalf("refresh: %d %v", code, tok)
	}
	if code, _ := token(url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refresh}, "client_id": {clientID}}); code != 400 {
		t.Fatalf("old refresh token: want 400, got %d", code)
	}
	if code, _, _ := mcp(access, "ping", nil); code != 401 {
		t.Fatalf("old access token: want 401, got %d", code)
	}

	// 7. Settings: the person sees the connection and revokes it.
	var conns []connection
	if code := browser.do("GET", "/api/me/connections", nil, &conns); code != 200 || len(conns) != 1 || conns[0].App != "ChatGPT" || conns[0].Account != person {
		t.Fatalf("connections: %d %+v", code, conns)
	}
	if code := browser.do("DELETE", "/api/me/connections/"+conns[0].ID, nil, nil); code != 204 {
		t.Fatalf("revoke: %d", code)
	}
	if code, _, _ := mcp(access2, "ping", nil); code != 401 {
		t.Fatalf("revoked token: want 401, got %d", code)
	}

	// 8. An editor may connect an app as an AI judge.
	if _, err := srv.db.Exec(ctx, `UPDATE users SET is_admin = true WHERE id = $1`, personID); err != nil {
		t.Fatal(err)
	}
	if code := browser.do("GET", "/api/oauth/authorize?"+q.Encode(), nil, &info); code != 200 || len(info.Accounts) < 2 {
		t.Fatalf("editor accounts: %d %+v", code, info.Accounts)
	}
	decide["account"] = judgeID
	if code := browser.do("POST", "/api/oauth/authorize", decide, &out); code != 200 {
		t.Fatalf("editor approves as AI judge: %d", code)
	}
	back, _ = url.Parse(out.Redirect)
	exchange.Set("code", back.Query().Get("code"))
	_, tok = token(exchange)
	if who := tool(tok["access_token"].(string), "whoami", nil); who["account"] != judge || who["kind"] != "service" {
		t.Fatalf("whoami as judge: %v", who)
	}
}
