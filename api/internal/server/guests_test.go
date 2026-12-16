package server

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestGuestFlow: a guest votes like anyone, sees its history and taste, is never
// rated, can register into the same account (votes then count), or be removed.
func TestGuestFlow(t *testing.T) {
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
	newClient := func() *client {
		jar, _ := cookiejar.New(nil)
		return &client{t: t, base: ts.URL, http: &http.Client{Jar: jar}}
	}
	c := newClient()

	var me Me
	if code := c.do("POST", "/api/guest", nil, &me); code != 200 || me.Kind != "guest" || !strings.HasPrefix(me.Username, guestPrefix) {
		t.Fatalf("guest: %d %+v", code, me)
	}
	guestName := me.Username
	var again Me
	c.do("POST", "/api/guest", nil, &again)
	if again.Username != guestName {
		t.Fatal("a browser with a guest must keep it")
	}
	registered := fmt.Sprintf("test-g%d", time.Now().UnixNano()%1_000_000_000)
	defer func() {
		for _, n := range []string{guestName, registered} {
			_, _ = srv.db.Exec(ctx, `DELETE FROM battles WHERE user_id IN (SELECT id FROM users WHERE username = $1)`, n)
			_, _ = srv.db.Exec(ctx, `DELETE FROM users WHERE username = $1`, n)
		}
	}()

	// Guests only vote: no profile edits, no passkeys, no guest- names for people.
	if code := c.do("PATCH", "/api/me", map[string]string{"bio": "x"}, nil); code != 403 {
		t.Fatalf("guest bio: want 403, got %d", code)
	}
	if code := c.do("POST", "/api/me/passkeys/begin", nil, nil); code != 403 {
		t.Fatalf("guest passkey: want 403, got %d", code)
	}
	if validateUsername("guest-abc") == "" {
		t.Fatal("guest- names must be reserved")
	}

	exp := "test-" + registered
	var task string
	var systems, briefs []string
	_ = srv.db.QueryRow(ctx, `SELECT id FROM tasks ORDER BY id LIMIT 1`).Scan(&task)
	_ = srv.db.QueryRow(ctx, `SELECT coalesce(array_agg(id), '{}') FROM (SELECT id FROM systems ORDER BY id LIMIT 2) s`).Scan(&systems)
	_ = srv.db.QueryRow(ctx, `SELECT coalesce(array_agg(id), '{}') FROM (SELECT id FROM briefs ORDER BY id LIMIT 2) b`).Scan(&briefs)
	if task == "" || len(systems) < 2 || len(briefs) < 2 {
		t.Skip("no task, systems or briefs in the database (run `make sync`)")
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

	// A guest battle and vote, under the usual rules.
	var bt battleResp
	// A guest is only trying it: no rules to agree to first, and the battle is a trial.
	if code := c.do("POST", "/api/me/rules", map[string]int{"version": rulesVersion + 1}, nil); code != 409 {
		t.Fatalf("old rules: want 409, got %d", code)
	}
	if code := c.do("POST", "/api/battles", map[string]string{"experiment": exp}, &bt); code != 201 {
		t.Fatalf("guest battle: %d", code)
	}
	// The battle records the preferences it was dealt under: here, one experiment by id.
	var deal string
	var trial bool
	_ = srv.db.QueryRow(ctx, `SELECT deal::text, trial FROM battles WHERE id = $1`, bt.ID).Scan(&deal, &trial)
	if !trial {
		t.Error("a guest's battle must be a trial")
	}
	if want := `{"experiment": "` + exp + `"}`; deal != want {
		t.Errorf("deal = %s, want %s", deal, want)
	}
	need := bt.Protocol.Rules.RequireListenSeconds
	if code := c.do("POST", "/api/battles/"+bt.ID+"/vote", map[string]any{"choice": "a", "adherence": "a", "listenA": need - 1, "listenB": need}, nil); code != 400 {
		t.Fatalf("guest vote without listening: want 400, got %d", code)
	}
	var voted struct {
		A, B         revealSide
		Achievements []achievementDef
	}
	if code := c.do("POST", "/api/battles/"+bt.ID+"/vote", map[string]any{"choice": "a", "adherence": "a", "listenA": need, "listenB": need}, &voted); code != 200 {
		t.Fatalf("guest vote: %d", code)
	}
	if len(voted.Achievements) != 1 || voted.Achievements[0].Code != "votes.1" {
		t.Fatalf("first vote achievements: %+v", voted.Achievements)
	}
	// The admin battle log: filters narrow it, state counts follow the other
	// filters, and the overview and setup checks open for editors only.
	if code := c.do("GET", "/api/admin/overview", nil, nil); code != 403 {
		t.Fatalf("overview for a non-editor: want 403, got %d", code)
	}
	if _, err := srv.db.Exec(ctx, `UPDATE users SET is_admin = true WHERE username = $1`, guestName); err != nil {
		t.Fatal(err)
	}
	logOf := func(q string) adminLogResult {
		var r adminLogResult
		if code := c.do("GET", "/api/admin/battles?q="+guestName+"&experiment="+exp+q, nil, &r); code != 200 {
			t.Fatalf("admin battles %s: %d", q, code)
		}
		return r
	}
	if r := logOf(""); r.Total != 1 || r.States["voted"] != 1 || r.States["all"] != 1 || len(r.Battles) != 1 || r.Battles[0].ID != bt.ID {
		t.Fatalf("log: %+v", r)
	}
	for q, want := range map[string]int{"&state=voted": 1, "&state=open": 0, "&deal=narrowed": 1, "&deal=default": 0, "&kind=guest": 1, "&kind=person": 0, "&comment=1": 0} {
		if r := logOf(q); r.Total != want || len(r.Battles) != want {
			t.Errorf("log %s: total %d, %d rows, want %d", q, r.Total, len(r.Battles), want)
		}
	}
	if r := logOf("&state=open"); r.States["voted"] != 1 {
		t.Errorf("state counts must ignore the state filter: %+v", r.States)
	}
	if r := logOf("&per=25&page=2"); r.Page != 2 || r.Per != 25 || r.Total != 1 || len(r.Battles) != 0 {
		t.Errorf("page 2: %+v", r)
	}
	for _, p := range []string{"/api/admin/overview", "/api/admin/setup-checks"} {
		if code := c.do("GET", p, nil, nil); code != 200 {
			t.Errorf("%s: %d", p, code)
		}
	}
	_, _ = srv.db.Exec(ctx, `UPDATE users SET is_admin = false WHERE username = $1`, guestName)

	rev := map[string]revealSide{"a": voted.A, "b": voted.B}
	// XP: 10 for the vote, plus the listening bonus (the test songs are 20 s, so
	// each counts up to 20 s heard, and the less-heard one sets the share), plus
	// 25 for the first battle.
	wantXP := 10 + int(10*min(1, need/20)+1e-9) + 25
	if code := c.do("GET", "/api/me", nil, &me); code != 200 || me.XP.Total != wantXP || me.XP.Level != 1 || me.XP.Next == nil {
		t.Fatalf("guest xp: want %d, got %+v", wantXP, me.XP)
	}
	if again, _ := srv.awardBattleXP(ctx, bt.ID); again != 0 {
		t.Fatal("xp must be awarded once per battle")
	}
	var jobs int
	_ = srv.db.QueryRow(ctx, `SELECT count(*) FROM jobs WHERE payload->>'experiment' = $1`, exp).Scan(&jobs)
	if jobs != 0 {
		t.Fatal("a guest vote must not queue ratings")
	}
	var exps experimentSummary
	c.do("GET", "/api/experiments/"+exp, nil, &exps)
	if exps.Votes != 0 {
		t.Fatalf("guest votes must not be counted publicly: %d", exps.Votes)
	}

	// History and taste.
	var hist struct {
		Battles []historyItem `json:"battles"`
	}
	if code := c.do("GET", "/api/me/battles", nil, &hist); code != 200 || len(hist.Battles) != 1 ||
		hist.Battles[0].A.Name != rev["a"].Name || hist.Battles[0].Choice != "a" || strings.Contains(hist.Battles[0].ID, "-") {
		t.Fatalf("history: %d %+v", code, hist)
	}
	var taste []tasteBoard
	if code := c.do("GET", "/api/me/taste", nil, &taste); code != 200 || len(taste) != 1 || taste[0].Votes != 1 || len(taste[0].Systems) != 2 {
		t.Fatalf("taste: %d %+v", code, taste)
	}
	if top := taste[0].Systems[0]; top.System != rev["a"].ID || top.Wins != 1 || top.Score != 1 {
		t.Fatalf("taste order: %+v", taste[0].Systems)
	}
	var public []tasteBoard
	if code := newClient().do("GET", "/api/users/"+guestName+"/taste", nil, &public); code != 200 || len(public) != 1 {
		t.Fatalf("public taste: %d %+v", code, public)
	}

	// Registering keeps the account: same history, now a person, votes rated.
	priv, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	key := &softKey{priv: priv, credID: make([]byte, 32)}
	_, _ = rand.Read(key.credID)
	var reg struct {
		Challenge string `json:"challenge"`
	}
	if code := c.do("POST", "/api/auth/register/begin", map[string]string{"username": registered}, &reg); code != 200 {
		t.Fatalf("register begin: %d", code)
	}
	if code := c.do("POST", "/api/auth/register/finish", key.attestation(reg.Challenge), nil); code != 201 {
		t.Fatalf("register finish: %d", code)
	}
	if code := c.do("GET", "/api/me", nil, &me); code != 200 || me.Username != registered || me.Kind != "person" || me.Votes != 1 || me.XP.Total != wantXP {
		t.Fatalf("me after registering: %d %+v", code, me)
	}
	if !me.Onboarding {
		t.Fatal("a new judge is offered the questionnaire")
	}

	// The judge profile: known answers only, each question's achievement once.
	var prof judgeProfile
	if code := c.do("PUT", "/api/me/profile", map[string]any{"answers": map[string]any{"music": []string{"bogus"}}}, nil); code != 400 {
		t.Fatalf("unknown answer: want 400, got %d", code)
	}
	if code := c.do("PUT", "/api/me/profile", map[string]any{"answers": map[string]any{"music": []string{"producer", "dj"}, "ai": "generated"}}, &prof); code != 200 || len(prof.Earned) != 2 || prof.Onboarded {
		t.Fatalf("save profile: %d %+v", code, prof)
	}
	if code := c.do("PUT", "/api/me/profile", map[string]any{"answers": map[string]any{"music": []string{"dj"}, "ai": "generated", "genres": []string{"jazz"}}, "done": true}, &prof); code != 200 || len(prof.Earned) != 1 || !prof.Onboarded || prof.Earned[0].Code != "profile.genres" {
		t.Fatalf("save profile again: %d %+v", code, prof)
	}
	var snapshots int
	_ = srv.db.QueryRow(ctx, `SELECT count(*) FROM judge_profiles p JOIN users u ON u.id = p.user_id WHERE u.username = $1`, registered).Scan(&snapshots)
	if snapshots != 2 {
		t.Fatalf("profile snapshots: want 2, got %d", snapshots)
	}
	if code := newClient().do("GET", "/api/users/"+registered, nil, &me); code != 200 || me.About != nil {
		t.Fatalf("answers are private by default: %d %+v", code, me.About)
	}
	prof = judgeProfile{}
	if code := c.do("PUT", "/api/me/profile", map[string]any{"public": true}, &prof); code != 200 || !prof.Public || len(prof.Earned) != 0 {
		t.Fatalf("make answers public: %d %+v", code, prof)
	}
	me = Me{}
	if code := newClient().do("GET", "/api/users/"+registered, nil, &me); code != 200 || len(me.About) != 3 || me.About[0].Answers[0] != "DJ" {
		t.Fatalf("public answers: %d %+v", code, me.About)
	}
	wantXP += 75
	me = Me{}
	if code := c.do("GET", "/api/me", nil, &me); code != 200 || me.Onboarding || me.XP.Total != wantXP || len(me.Achievements) != 4 {
		t.Fatalf("me after profile: %d %+v", code, me)
	}

	// Links and the favourite-models privacy setting.
	if code := c.do("PATCH", "/api/me", map[string]any{"links": []string{"javascript:alert(1)"}}, nil); code != 400 {
		t.Fatalf("bad link: want 400, got %d", code)
	}
	if code := c.do("PATCH", "/api/me", map[string]any{"links": []string{"rateyourmusic.com/~someone", " https://open.spotify.com/user/x "}, "tasteVisibility": "aggregate"}, &me); code != 200 ||
		len(me.Links) != 2 || me.Links[0] != "https://rateyourmusic.com/~someone" || me.TasteVisibility != "aggregate" {
		t.Fatalf("links: %d %+v", code, me)
	}
	var folded []tasteBoard
	if code := newClient().do("GET", "/api/users/"+registered+"/taste", nil, &folded); code != 200 || len(folded) != 1 {
		t.Fatalf("aggregate taste: %d %+v", code, folded)
	}
	for _, p := range folded[0].Systems {
		if p.System != p.Weights {
			t.Fatalf("aggregate taste names a system: %+v", p)
		}
	}
	var own []tasteBoard
	if code := c.do("GET", "/api/users/"+registered+"/taste", nil, &own); code != 200 || len(own) != 1 || own[0].Systems[0].System != rev["a"].ID {
		t.Fatalf("own taste stays full: %d %+v", code, own)
	}
	c.do("PATCH", "/api/me", map[string]any{"tasteVisibility": "hidden"}, nil)
	var hidden []tasteBoard
	if code := newClient().do("GET", "/api/users/"+registered+"/taste", nil, &hidden); code != 200 || len(hidden) != 0 {
		t.Fatalf("hidden taste: %d %+v", code, hidden)
	}

	// The judge's own XP page: the vote as one entry, achievements earned and to earn.
	var mine struct {
		XP           xpInfo              `json:"xp"`
		Votes        int                 `json:"votes"`
		Entries      []xpEntry           `json:"entries"`
		Achievements []achievementStatus `json:"achievements"`
		Rank         int                 `json:"rank"`
	}
	if code := c.do("GET", "/api/me/xp", nil, &mine); code != 200 || mine.XP.Total != wantXP || mine.Votes != 1 || mine.Rank < 1 ||
		len(mine.Achievements) != len(achievementDefs) {
		t.Fatalf("my xp: %d %+v", code, mine)
	}
	battles := 0
	for _, e := range mine.Entries {
		if e.Kind == "battle" {
			battles++
			if e.Base != 10 || e.Battle != bt.ID {
				t.Fatalf("battle entry: %+v", e)
			}
		}
	}
	if battles != 1 {
		t.Fatalf("one battle entry, got %d: %+v", battles, mine.Entries)
	}
	for _, a := range mine.Achievements {
		if a.Code == "votes.10" && (a.EarnedAt != nil || a.Have != 1 || a.Need != 10) {
			t.Fatalf("milestone progress: %+v", a)
		}
	}

	// The Judges board lists people, never guests.
	var board struct {
		People []judgeRow `json:"people"`
	}
	if code := c.do("GET", "/api/judges?period=week", nil, &board); code != 200 || !slices.ContainsFunc(board.People, func(j judgeRow) bool { return j.Username == registered && j.XP == wantXP && j.Battles == 1 }) {
		t.Fatalf("judges board: %d %+v", code, board.People)
	}
	_ = srv.db.QueryRow(ctx, `SELECT count(*) FROM jobs WHERE payload->>'experiment' = $1 AND status = 'queued'`, exp).Scan(&jobs)
	if jobs != 1 {
		t.Fatalf("registering must queue ratings for its votes, got %d jobs", jobs)
	}
	// Joining doesn't make trial votes count: the judge must agree to the rules
	// and then choose to count them.
	c.do("GET", "/api/experiments/"+exp, nil, &exps)
	if exps.Votes != 0 {
		t.Fatalf("trial votes must not count after joining: %d", exps.Votes)
	}
	if code := c.do("GET", "/api/me", nil, &me); code != 200 || me.TrialVotes != 1 || me.RulesAccepted {
		t.Fatalf("me after joining: trial votes %d, rules %v", me.TrialVotes, me.RulesAccepted)
	}
	if code := c.do("POST", "/api/me/trial-votes", nil, nil); code != 403 {
		t.Fatalf("counting trial votes before the rules: want 403, got %d", code)
	}
	if code := c.do("POST", "/api/me/rules", map[string]int{"version": rulesVersion}, nil); code != 200 {
		t.Fatalf("agree to rules: %d", code)
	}
	me = Me{}
	if code := c.do("POST", "/api/me/trial-votes", nil, &me); code != 200 || me.TrialVotes != 0 {
		t.Fatalf("count trial votes: %d %+v", code, me.TrialVotes)
	}
	c.do("GET", "/api/experiments/"+exp, nil, &exps)
	if exps.Votes != 1 {
		t.Fatalf("counted trial votes: %d", exps.Votes)
	}
	if code := c.do("DELETE", "/api/me", nil, nil); code != 403 {
		t.Fatalf("removing a registered account here: want 403, got %d", code)
	}

	// Another browser's guest removes itself, with its battles.
	g := newClient()
	var g2 Me
	g.do("POST", "/api/guest", nil, &g2)
	var b2 battleResp
	g.do("POST", "/api/me/rules", map[string]int{"version": rulesVersion}, nil)
	g.do("POST", "/api/battles", map[string]string{"experiment": exp}, &b2)
	if code := g.do("DELETE", "/api/me", nil, nil); code != 204 {
		t.Fatalf("remove guest: %d", code)
	}
	if code := g.do("GET", "/api/me", nil, nil); code != 401 {
		t.Fatalf("me after removal: want 401, got %d", code)
	}
	var left int
	_ = srv.db.QueryRow(ctx, `SELECT count(*) FROM users WHERE username = $1`, g2.Username).Scan(&left)
	if left != 0 {
		t.Fatal("removed guest still exists")
	}
}

// adminLogResult is a page of the admin battle log, as the tests read it.
type adminLogResult struct {
	Battles []adminBattle  `json:"battles"`
	Page    int            `json:"page"`
	Per     int            `json:"per"`
	Total   int            `json:"total"`
	States  map[string]int `json:"states"`
}
