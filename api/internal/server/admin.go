package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The admin battle log: every battle ever dealt, open or voted, newest first,
// with who voted, what they chose, and which outputs (system, take) were played.
// Editors only (requireAdmin). Unlike the blind battle view, it names the
// systems and shows what each service reports it actually used (its rewritten
// style, its own lyrics), next to the brief's own prompt that voters saw.

type adminSide struct {
	Output    string          `json:"output"`
	System    string          `json:"system"`
	Name      string          `json:"name"`
	Take      int             `json:"take"`
	DurationS float64         `json:"durationS"`
	AudioURL  string          `json:"audioUrl"`
	Model     string          `json:"model"`
	Used      json.RawMessage `json:"used"`
}

type adminBattle struct {
	ID         string     `json:"id"`
	Experiment string     `json:"experiment"`
	Brief      string     `json:"brief"`
	BriefTitle string     `json:"briefTitle"`
	Prompt     string     `json:"prompt"`
	Lyrics     *string    `json:"lyrics"`
	User       string     `json:"user"`
	UserKind   string     `json:"userKind"` // person, or service (an AI judge)
	CreatedAt  time.Time  `json:"createdAt"`
	VotedAt    *time.Time `json:"votedAt"`
	// voted; skipped (the listener pressed Skip: that pair never comes back);
	// put_back (New battle or changed preferences: the pair may come back);
	// open (dealt, unanswered, still returned to its listener); abandoned
	// (unanswered past pendingBattleTTL). Only voted battles count.
	Status    string   `json:"status"`
	Choice    *string  `json:"choice"`
	Adherence *string  `json:"adherence"` // which follows the request more closely: a, b or tie
	Reasons   []string `json:"reasons"`
	ListenA   *float64 `json:"listenA"`
	ListenB   *float64 `json:"listenB"`
	// The side(s) marked unlistenable, and why the listener chose as they did.
	Unlistenable *string `json:"unlistenable"`
	Comment      *string `json:"comment"`
	// What the web player played of each track, in order (battles.listening), or null.
	Listening json.RawMessage `json:"listening"`
	// The battle preferences it was dealt under (migration 0026): {} the
	// default, null unknown (dealt before the column existed).
	Deal json.RawMessage `json:"deal"`
	// A's expected win chance from settled ratings, and whether the "Close
	// match" label was shown (migration 0023).
	ExpectedA  *float64          `json:"expectedA"`
	CloseLabel *bool             `json:"closeLabel"`
	SetupCheck *adminBattleSetup `json:"setupCheck"`
	A          adminSide         `json:"a"`
	B          adminSide         `json:"b"`
}

// adminBattleSetup: the setup check a vote was made with, as editors see it on one battle.
type adminBattleSetup struct {
	Device          string `json:"device"`
	Stereo          *bool  `json:"stereo"`
	Headphones      *bool  `json:"headphones"`
	CompressionKbps *int   `json:"compressionKbps"`
	Compression     *bool  `json:"compression"`
	Bass            *bool  `json:"bass"`
}

type adminCount struct {
	Experiment string `json:"experiment"`
	Total      int    `json:"total"`
	Voted      int    `json:"voted"`
	Open       int    `json:"open"`
	Skipped    int    `json:"skipped"`
	PutBack    int    `json:"putBack"`
	Abandoned  int    `json:"abandoned"`
	Voters     int    `json:"voters"`
}

// battleStates are the log's states; only voted battles count.
var battleStates = []string{"voted", "open", "put_back", "skipped", "abandoned"}

// adminBattles (GET /api/admin/battles): the battle log, newest first, a page
// at a time. Filters: experiment, state, kind (person, service, guest), q (a
// judge's username, or a brief's id or title), system (on either side),
// comment=1 (has a comment), deal (default, narrowed or unknown preferences).
// states counts each state under the other filters, so the state chips show
// what choosing them would give.
func (s *Server) adminBattles(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := r.URL.Query()
	cutoff := time.Now().Add(-pendingBattleTTL)
	per, _ := strconv.Atoi(q.Get("per"))
	if per != 25 && per != 50 && per != 100 && per != 200 {
		per = 50
	}
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	state := q.Get("state")
	if !slices.Contains(battleStates, state) {
		state = "all"
	}

	// The filters other than state, as SQL over the joins of adminBattleSelect.
	// $1 is the cutoff for open battles; typed here because a query without a
	// state filter would otherwise not use it.
	where := []string{"$1::timestamptz IS NOT NULL"}
	args := []any{cutoff}
	arg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	if v := q.Get("experiment"); v != "" {
		where = append(where, "b.experiment_id = "+arg(v))
	}
	if v := q.Get("kind"); v == "person" || v == "service" || v == "guest" {
		where = append(where, "u.kind = "+arg(v))
	}
	if v := strings.TrimSpace(q.Get("q")); v != "" {
		p := arg("%" + strings.ToLower(v) + "%")
		where = append(where, fmt.Sprintf("(lower(u.username) LIKE %[1]s OR lower(b.brief_id) LIKE %[1]s OR lower(br.title) LIKE %[1]s)", p))
	}
	if v := q.Get("system"); v != "" {
		p := arg(v)
		where = append(where, fmt.Sprintf("(oa.system_id = %[1]s OR ob.system_id = %[1]s)", p))
	}
	if q.Get("comment") == "1" {
		where = append(where, "coalesce(b.comment, '') <> ''")
	}
	switch q.Get("deal") {
	case "default":
		where = append(where, "b.deal = '{}'::jsonb")
	case "narrowed":
		where = append(where, "b.deal IS NOT NULL AND b.deal <> '{}'::jsonb")
	case "unknown":
		where = append(where, "b.deal IS NULL")
	}
	cond := strings.Join(where, " AND ")
	stateOf := `CASE WHEN b.voted_at IS NOT NULL THEN 'voted' WHEN b.skipped_at IS NOT NULL THEN 'skipped'
		WHEN b.put_back_at IS NOT NULL THEN 'put_back' WHEN b.created_at > $1 THEN 'open' ELSE 'abandoned' END`

	states := map[string]int{"all": 0}
	for _, st := range battleStates {
		states[st] = 0
	}
	srows, err := s.db.Query(ctx, `SELECT `+stateOf+`, count(*) FROM battles b
		JOIN briefs br ON br.id = b.brief_id JOIN users u ON u.id = b.user_id
		JOIN outputs oa ON oa.id = b.output_a JOIN outputs ob ON ob.id = b.output_b
		WHERE `+cond+` GROUP BY 1`, args...)
	if err != nil {
		s.internal(w, err)
		return
	}
	for srows.Next() {
		var st string
		var n int
		if err := srows.Scan(&st, &n); err != nil {
			srows.Close()
			s.internal(w, err)
			return
		}
		states[st] = n
		states["all"] += n
	}
	srows.Close()

	if state != "all" {
		cond += " AND " + stateOf + " = " + arg(state)
	}
	rows, err := s.db.Query(ctx, adminBattleSelect+` WHERE `+cond+` ORDER BY b.created_at DESC LIMIT `+arg(per)+` OFFSET `+arg((page-1)*per), args...)
	if err != nil {
		s.internal(w, err)
		return
	}
	defer rows.Close()
	out := []adminBattle{}
	for rows.Next() {
		b, err := scanAdminBattle(rows, cutoff)
		if err != nil {
			s.internal(w, err)
			return
		}
		out = append(out, b)
	}
	if err := rows.Err(); err != nil {
		s.internal(w, err)
		return
	}

	// The choices for the filters: experiments and systems that have battles.
	experiments, err := s.queryStrings(ctx, `SELECT DISTINCT experiment_id FROM battles ORDER BY 1`)
	if err != nil {
		s.internal(w, err)
		return
	}
	type option struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	systems := []option{}
	orows, err := s.db.Query(ctx, `SELECT s.id, s.name FROM systems s
		WHERE EXISTS (SELECT 1 FROM battles b JOIN outputs o ON o.id IN (b.output_a, b.output_b) WHERE o.system_id = s.id)
		ORDER BY lower(s.name), s.id`)
	if err != nil {
		s.internal(w, err)
		return
	}
	defer orows.Close()
	for orows.Next() {
		var o option
		if err := orows.Scan(&o.ID, &o.Name); err != nil {
			s.internal(w, err)
			return
		}
		systems = append(systems, o)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"battles": out, "page": page, "per": per, "total": states[state], "states": states,
		"experiments": experiments, "systems": systems,
	})
}

// queryStrings runs a query of one text column.
func (s *Server) queryStrings(ctx context.Context, query string, args ...any) ([]string, error) {
	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// adminBattleSelect and scanAdminBattle are shared by the log and the battle page.
const adminBattleSelect = `SELECT b.id::text, b.experiment_id, b.brief_id, br.title, br.prompt, br.meta->>'lyrics',
			u.username, u.kind, b.unlistenable, b.comment, b.created_at, b.voted_at, b.skipped_at, b.put_back_at, b.choice, b.adherence, coalesce(b.reasons, '{}'), b.listen_a_s, b.listen_b_s, coalesce(b.listening, 'null'),
			coalesce(b.deal, 'null'), b.expected_a, b.close_label, sc.device, sc.stereo, sc.headphones, sc.compression_kbps, sc.compression, sc.bass,
			oa.id::text, oa.system_id, coalesce(sa.name, oa.system_id), oa.take, oa.duration_s, oa.audio_key,
			coalesce(oa.meta->>'model_version', ''), coalesce(oa.meta->'used', 'null'),
			ob.id::text, ob.system_id, coalesce(sb.name, ob.system_id), ob.take, ob.duration_s, ob.audio_key,
			coalesce(ob.meta->>'model_version', ''), coalesce(ob.meta->'used', 'null')
		FROM battles b
		JOIN briefs br ON br.id = b.brief_id
		JOIN users u ON u.id = b.user_id
		JOIN outputs oa ON oa.id = b.output_a
		JOIN outputs ob ON ob.id = b.output_b
		LEFT JOIN systems sa ON sa.id = oa.system_id
		LEFT JOIN systems sb ON sb.id = ob.system_id
		LEFT JOIN setup_checks sc ON sc.id = b.setup_check`

func scanAdminBattle(row interface{ Scan(...any) error }, cutoff time.Time) (adminBattle, error) {
	var b adminBattle
	var keyA, keyB string
	var skipped, putBack *time.Time
	var device *string
	var sc adminBattleSetup
	if err := row.Scan(&b.ID, &b.Experiment, &b.Brief, &b.BriefTitle, &b.Prompt, &b.Lyrics,
		&b.User, &b.UserKind, &b.Unlistenable, &b.Comment, &b.CreatedAt, &b.VotedAt, &skipped, &putBack, &b.Choice, &b.Adherence, &b.Reasons, &b.ListenA, &b.ListenB, &b.Listening,
		&b.Deal, &b.ExpectedA, &b.CloseLabel, &device, &sc.Stereo, &sc.Headphones, &sc.CompressionKbps, &sc.Compression, &sc.Bass,
		&b.A.Output, &b.A.System, &b.A.Name, &b.A.Take, &b.A.DurationS, &keyA, &b.A.Model, &b.A.Used,
		&b.B.Output, &b.B.System, &b.B.Name, &b.B.Take, &b.B.DurationS, &keyB, &b.B.Model, &b.B.Used); err != nil {
		return b, err
	}
	b.A.AudioURL, b.B.AudioURL = mediaURL(keyA), mediaURL(keyB)
	if device != nil {
		sc.Device = *device
		b.SetupCheck = &sc
	}
	switch {
	case b.VotedAt != nil:
		b.Status = "voted"
	case skipped != nil:
		b.Status = "skipped"
	case putBack != nil:
		b.Status = "put_back"
	case b.CreatedAt.After(cutoff):
		b.Status = "open"
	default:
		b.Status = "abandoned"
	}
	return b, nil
}

// adminBattle (GET /api/admin/battles/{id}): one battle with everything editors see.
func (s *Server) adminBattle(w http.ResponseWriter, r *http.Request) {
	id, ok := battleID(r.PathValue("id"))
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "No such battle.")
		return
	}
	b, err := scanAdminBattle(s.db.QueryRow(r.Context(), adminBattleSelect+` WHERE b.id = $1`, id), time.Now().Add(-pendingBattleTTL))
	if isNotFound(err) {
		writeErr(w, http.StatusNotFound, "not_found", "No such battle.")
		return
	} else if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}
