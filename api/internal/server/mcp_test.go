package server

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestMCPJudge: an AI judge connects over MCP (key in the URL, as ChatGPT
// does, or in the header), deals a battle, hears both original files, votes.
func TestMCPJudge(t *testing.T) {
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

	judge := fmt.Sprintf("test-mcp-%d", time.Now().UnixNano()%1_000_000_000)
	exp := "test-" + judge
	defer func() {
		for _, q := range []string{
			`DELETE FROM jobs WHERE payload->>'experiment' = $1`, `DELETE FROM battles WHERE experiment_id = $1`,
			`DELETE FROM outputs WHERE experiment_id = $1`, `DELETE FROM leaderboards WHERE experiment_id = $1`,
			`DELETE FROM experiments WHERE id = $1`,
		} {
			_, _ = srv.db.Exec(ctx, q, exp)
		}
		_, _ = srv.db.Exec(ctx, `DELETE FROM users WHERE username = $1`, judge)
	}()
	var uid string
	if err := srv.db.QueryRow(ctx, `INSERT INTO users (username, webauthn_id, kind) VALUES ($1, decode(md5($1), 'hex'), 'service') RETURNING id::text`, judge).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	key, _, err := srv.insertKey(httptest.NewRequest("POST", "/", nil), uid)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := srv.db.Exec(ctx, `INSERT INTO experiments (id, task_id, status, systems) VALUES ($1, $2, 'active', $3)`, exp, task, systems); err != nil {
		t.Fatal(err)
	}
	songs := map[string][]byte{}
	for i, sys := range systems {
		k := fmt.Sprintf("test/%s-%d.m4a", judge, i)
		songs[k] = []byte(fmt.Sprintf("not really audio, song %d", i))
		_ = os.MkdirAll(filepath.Join(media, "test"), 0o755)
		if err := os.WriteFile(filepath.Join(media, k), songs[k], 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := srv.db.Exec(ctx, `INSERT INTO outputs (experiment_id, system_id, brief_id, take, source_sha256, audio_key, duration_s)
			VALUES ($1, $2, $3, 1, 'test', $4, 20)`, exp, sys, briefs[0], k); err != nil {
			t.Fatal(err)
		}
	}

	n := 0
	rpc := func(url, auth, method string, params any) (int, map[string]any) {
		n++
		body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": n, "method": method, "params": params})
		req, _ := http.NewRequest("POST", ts.URL+url, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		req.Header.Set("Origin", "https://chatgpt.com") // a foreign origin must not matter here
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
	path := "/api/mcp/" + key
	call := func(tool string, args map[string]any) (map[string]any, bool) {
		code, out := rpc(path, "", "tools/call", map[string]any{"name": tool, "arguments": args})
		res, _ := out["result"].(map[string]any)
		if code != 200 || res == nil {
			t.Fatalf("%s: %d %v", tool, code, out)
		}
		isErr, _ := res["isError"].(bool)
		return res, isErr
	}
	structured := func(res map[string]any) map[string]any { m, _ := res["structuredContent"].(map[string]any); return m }

	// Connecting: a wrong key fails at once; the header works like the path.
	if code, _ := rpc("/api/mcp/mib_nope", "", "initialize", map[string]any{"protocolVersion": "2025-06-18"}); code != 401 {
		t.Fatalf("bad key: want 401, got %d", code)
	}
	if code, out := rpc("/api/mcp", key, "ping", nil); code != 200 || out["result"] == nil {
		t.Fatalf("header key: %d %v", code, out)
	}
	code, out := rpc(path, "", "initialize", map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "test"}})
	init, _ := out["result"].(map[string]any)
	if code != 200 || init["protocolVersion"] != "2025-06-18" || !strings.Contains(fmt.Sprint(init["instructions"]), "Judge only what you actually hear") {
		t.Fatalf("initialize: %d %v", code, out)
	}
	note, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"})
	if res, _ := http.Post(ts.URL+path, "application/json", bytes.NewReader(note)); res.StatusCode != 202 {
		t.Fatalf("notification: want 202, got %d", res.StatusCode)
	}
	_, out = rpc(path, "", "tools/list", nil)
	if tools, _ := out["result"].(map[string]any)["tools"].([]any); len(tools) != len(mcpTools) {
		t.Fatalf("tools/list: %v", out)
	}

	if res, isErr := call("whoami", nil); isErr || structured(res)["account"] != judge {
		t.Fatalf("whoami: %v", res)
	}
	res, isErr := call("next_battle", map[string]any{"experiment": exp})
	b := structured(res)
	id, _ := b["battle_id"].(string)
	if isErr || id == "" || b["question"] == "" || b["request"] == nil {
		t.Fatalf("next_battle: %v", res)
	}

	// listen: the original file, byte for byte, as audio content.
	heard := map[string]bool{}
	for _, side := range []string{"a", "b"} {
		// By default only a link: a client that cannot play audio must not get megabytes of base64.
		res, isErr := call("listen", map[string]any{"battle_id": id, "side": side})
		content, _ := res["content"].([]any)
		if isErr || len(content) != 2 || !strings.HasPrefix(fmt.Sprint(res["structuredContent"].(map[string]any)["audio_url"]), testOrigin+"/api/media/") {
			t.Fatalf("listen %s: %v", side, res)
		}
		res, isErr = call("listen", map[string]any{"battle_id": id, "side": side, "inline_audio": true})
		content, _ = res["content"].([]any)
		if isErr || len(content) != 3 {
			t.Fatalf("listen %s inline: %v", side, res)
		}
		audio, _ := content[2].(map[string]any)
		data, _ := base64.StdEncoding.DecodeString(fmt.Sprint(audio["data"]))
		if audio["type"] != "audio" || audio["mimeType"] != "audio/mp4" {
			t.Fatalf("listen %s: %v", side, audio["type"])
		}
		for _, song := range songs {
			if bytes.Equal(song, data) {
				heard[string(song)] = true
			}
		}
	}
	if len(heard) != 2 {
		t.Fatal("listen must return both original files unchanged")
	}

	if _, isErr := call("vote", map[string]any{"battle_id": id, "choice": "a", "comment": "ok"}); !isErr {
		t.Fatal("a vote without a real comment must fail")
	}
	vote := map[string]any{"battle_id": id, "choice": "a", "comment": "A has the clearer vocal and follows the lyrics."}
	if b["secondary"] != nil {
		vote["adherence"] = "a"
	}
	res, isErr = call("vote", vote)
	if rev, _ := structured(res)["revealed"].(map[string]any); isErr || rev["a"] == "" || rev["b"] == "" {
		t.Fatalf("vote: %v", res)
	}
	// An AI judge earns the vote's 10 XP and the first battle's 25; without the
	// web player there is no listening bonus.
	var xp int
	_ = srv.db.QueryRow(ctx, `SELECT xp FROM users WHERE username = $1`, judge).Scan(&xp)
	if xp != 35 {
		t.Fatalf("AI judge xp: want 35, got %d", xp)
	}
	if _, isErr := call("listen", map[string]any{"battle_id": id, "side": "a"}); !isErr {
		t.Fatal("a voted battle must not be playable through listen")
	}
	if res, _ := call("next_battle", map[string]any{"experiment": exp}); structured(res)["done"] != true {
		t.Fatalf("no battles left: %v", res)
	}
}
