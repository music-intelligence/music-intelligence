package server

import (
	"net/http"
	"strconv"
	"time"
)

// The admin Overview: how the arena is doing at a glance. Votes over the last
// days by kind of judge, the judges and experiments behind them, the latest
// comments, and what needs an editor (open battles, takes marked unlistenable
// or flagged by the technical checks). Editors only.

type overviewDay struct {
	Day     string `json:"day"` // YYYY-MM-DD, UTC
	Person  int    `json:"person"`
	Service int    `json:"service"`
	Guest   int    `json:"guest"`
	Dealt   int    `json:"dealt"`
}

type overviewJudge struct {
	User   string     `json:"user"`
	Kind   string     `json:"kind"`
	Votes  int        `json:"votes"`
	LastAt *time.Time `json:"lastAt"`
}

type overviewExperiment struct {
	Experiment string `json:"experiment"`
	Task       string `json:"task"`
	Votes      int    `json:"votes"`
	Votes7d    int    `json:"votes7d"`
	Voters     int    `json:"voters"`
	Takes      int    `json:"takes"`
}

type overviewComment struct {
	Battle  string    `json:"battle"`
	User    string    `json:"user"`
	Kind    string    `json:"kind"`
	Brief   string    `json:"brief"`
	Comment string    `json:"comment"`
	At      time.Time `json:"at"`
}

type overviewTotals struct {
	Votes        int `json:"votes"`
	Votes24h     int `json:"votes24h"`
	Votes7d      int `json:"votes7d"`
	VotesPrev7d  int `json:"votesPrev7d"`
	Judges7d     int `json:"judges7d"`
	JudgesPrev7d int `json:"judgesPrev7d"`
	OpenNow      int `json:"openNow"`
	People       int `json:"people"`
	NewPeople7d  int `json:"newPeople7d"`
	Guests7d     int `json:"guests7d"`
	AIJudges     int `json:"aiJudges"`
	Takes        int `json:"takes"`
	Unheard      int `json:"unheard"`
	Flagged      int `json:"flagged"`
	Unlistenable int `json:"unlistenable"`
	SetupChecks  int `json:"setupChecks7d"`
	Comments7d   int `json:"comments7d"`
}

// overviewDays is how many days the votes chart shows.
const overviewDays = 30

func (s *Server) adminOverview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	now := time.Now()
	cutoff := now.Add(-pendingBattleTTL)
	var t overviewTotals
	err := s.db.QueryRow(ctx, `SELECT
			(SELECT count(*) FROM battles WHERE voted_at IS NOT NULL),
			(SELECT count(*) FROM battles WHERE voted_at > now() - interval '1 day'),
			(SELECT count(*) FROM battles WHERE voted_at > now() - interval '7 days'),
			(SELECT count(*) FROM battles WHERE voted_at > now() - interval '14 days' AND voted_at <= now() - interval '7 days'),
			(SELECT count(DISTINCT user_id) FROM battles WHERE voted_at > now() - interval '7 days'),
			(SELECT count(DISTINCT user_id) FROM battles WHERE voted_at > now() - interval '14 days' AND voted_at <= now() - interval '7 days'),
			(SELECT count(*) FROM battles WHERE voted_at IS NULL AND skipped_at IS NULL AND put_back_at IS NULL AND created_at > $1),
			(SELECT count(*) FROM users WHERE kind = 'person'),
			(SELECT count(*) FROM users WHERE kind = 'person' AND created_at > now() - interval '7 days'),
			(SELECT count(*) FROM users WHERE kind = 'guest' AND created_at > now() - interval '7 days'),
			(SELECT count(*) FROM users WHERE kind = 'service'),
			(SELECT count(*) FROM outputs),
			(SELECT count(*) FROM outputs o WHERE NOT EXISTS (SELECT 1 FROM battles b WHERE b.voted_at IS NOT NULL AND o.id IN (b.output_a, b.output_b))),
			(SELECT count(*) FROM outputs WHERE jsonb_array_length(coalesce(meta->'checks'->'flags', '[]')) > 0),
			(SELECT count(DISTINCT CASE WHEN unlistenable = 'a' THEN output_a WHEN unlistenable = 'b' THEN output_b END)
				+ count(*) FILTER (WHERE unlistenable = 'both') FROM battles WHERE voted_at IS NOT NULL AND unlistenable IS NOT NULL),
			(SELECT count(*) FROM setup_checks WHERE created_at > now() - interval '7 days'),
			(SELECT count(*) FROM battles WHERE coalesce(comment, '') <> '' AND voted_at > now() - interval '7 days')`, cutoff).Scan(
		&t.Votes, &t.Votes24h, &t.Votes7d, &t.VotesPrev7d, &t.Judges7d, &t.JudgesPrev7d, &t.OpenNow,
		&t.People, &t.NewPeople7d, &t.Guests7d, &t.AIJudges, &t.Takes, &t.Unheard, &t.Flagged, &t.Unlistenable,
		&t.SetupChecks, &t.Comments7d)
	if err != nil {
		s.internal(w, err)
		return
	}

	days := []overviewDay{}
	drows, err := s.db.Query(ctx, `WITH d AS (
			SELECT generate_series((now() AT TIME ZONE 'UTC')::date - ($1::int - 1), (now() AT TIME ZONE 'UTC')::date, '1 day')::date AS day)
		SELECT to_char(d.day, 'YYYY-MM-DD'),
			count(b.id) FILTER (WHERE (b.voted_at AT TIME ZONE 'UTC')::date = d.day AND u.kind = 'person'),
			count(b.id) FILTER (WHERE (b.voted_at AT TIME ZONE 'UTC')::date = d.day AND u.kind = 'service'),
			count(b.id) FILTER (WHERE (b.voted_at AT TIME ZONE 'UTC')::date = d.day AND u.kind = 'guest'),
			count(b.id) FILTER (WHERE (b.created_at AT TIME ZONE 'UTC')::date = d.day)
		FROM d
		LEFT JOIN battles b ON (b.created_at AT TIME ZONE 'UTC')::date = d.day OR (b.voted_at AT TIME ZONE 'UTC')::date = d.day
		LEFT JOIN users u ON u.id = b.user_id
		GROUP BY d.day ORDER BY d.day`, overviewDays)
	if err != nil {
		s.internal(w, err)
		return
	}
	for drows.Next() {
		var d overviewDay
		if err := drows.Scan(&d.Day, &d.Person, &d.Service, &d.Guest, &d.Dealt); err != nil {
			drows.Close()
			s.internal(w, err)
			return
		}
		days = append(days, d)
	}
	drows.Close()

	judges := []overviewJudge{}
	jrows, err := s.db.Query(ctx, `SELECT u.username, u.kind, count(*), max(b.voted_at)
		FROM battles b JOIN users u ON u.id = b.user_id
		WHERE b.voted_at > now() - interval '30 days'
		GROUP BY u.id ORDER BY count(*) DESC, max(b.voted_at) DESC LIMIT 8`)
	if err != nil {
		s.internal(w, err)
		return
	}
	for jrows.Next() {
		var j overviewJudge
		if err := jrows.Scan(&j.User, &j.Kind, &j.Votes, &j.LastAt); err != nil {
			jrows.Close()
			s.internal(w, err)
			return
		}
		judges = append(judges, j)
	}
	jrows.Close()

	experiments := []overviewExperiment{}
	erows, err := s.db.Query(ctx, `SELECT e.id, t.title,
			(SELECT count(*) FROM battles b WHERE b.experiment_id = e.id AND b.voted_at IS NOT NULL),
			(SELECT count(*) FROM battles b WHERE b.experiment_id = e.id AND b.voted_at > now() - interval '7 days'),
			(SELECT count(DISTINCT user_id) FROM battles b WHERE b.experiment_id = e.id AND b.voted_at IS NOT NULL),
			(SELECT count(*) FROM outputs o WHERE o.experiment_id = e.id)
		FROM experiments e JOIN tasks t ON t.id = e.task_id
		WHERE EXISTS (SELECT 1 FROM outputs o WHERE o.experiment_id = e.id)
		ORDER BY 4 DESC, 3 DESC, e.id`)
	if err != nil {
		s.internal(w, err)
		return
	}
	for erows.Next() {
		var e overviewExperiment
		if err := erows.Scan(&e.Experiment, &e.Task, &e.Votes, &e.Votes7d, &e.Voters, &e.Takes); err != nil {
			erows.Close()
			s.internal(w, err)
			return
		}
		experiments = append(experiments, e)
	}
	erows.Close()

	comments := []overviewComment{}
	crows, err := s.db.Query(ctx, `SELECT b.id::text, u.username, u.kind, b.brief_id, b.comment, coalesce(b.voted_at, b.created_at)
		FROM battles b JOIN users u ON u.id = b.user_id
		WHERE coalesce(b.comment, '') <> ''
		ORDER BY coalesce(b.voted_at, b.created_at) DESC LIMIT 6`)
	if err != nil {
		s.internal(w, err)
		return
	}
	defer crows.Close()
	for crows.Next() {
		var c overviewComment
		if err := crows.Scan(&c.Battle, &c.User, &c.Kind, &c.Brief, &c.Comment, &c.At); err != nil {
			s.internal(w, err)
			return
		}
		comments = append(comments, c)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"totals": t, "days": days, "judges": judges, "experiments": experiments, "comments": comments,
	})
}

// The admin Setup checks page: every check a judge saved, newest first, a page
// at a time, with how many votes were made under it, and how often each part
// passes.

type adminSetupCheck struct {
	ID              string     `json:"id"`
	User            string     `json:"user"`
	Kind            string     `json:"kind"`
	CreatedAt       time.Time  `json:"createdAt"`
	ValidUntil      time.Time  `json:"validUntil"`
	Device          string     `json:"device"`
	Stereo          *bool      `json:"stereo"`
	Headphones      *bool      `json:"headphones"`
	Compression     *bool      `json:"compression"`
	CompressionKbps *int       `json:"compressionKbps"`
	Bass            *bool      `json:"bass"`
	Votes           int        `json:"votes"`
	LastVoteAt      *time.Time `json:"lastVoteAt"`
	UserAgent       *string    `json:"userAgent"`
}

type setupPartRate struct {
	Part   string `json:"part"`
	Ran    int    `json:"ran"`
	Passed int    `json:"passed"`
}

func (s *Server) adminSetupChecks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := r.URL.Query()
	per, _ := strconv.Atoi(q.Get("per"))
	if per != 25 && per != 50 && per != 100 {
		per = 50
	}
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	device := q.Get("device")

	var total int
	if err := s.db.QueryRow(ctx, `SELECT count(*) FROM setup_checks WHERE ($1 = '' OR device = $1)`, device).Scan(&total); err != nil {
		s.internal(w, err)
		return
	}
	rates := []setupPartRate{}
	rrows, err := s.db.Query(ctx, `SELECT p.part, count(p.ok), count(*) FILTER (WHERE p.ok)
		FROM setup_checks sc, LATERAL (VALUES ('stereo', sc.stereo), ('headphones', sc.headphones), ('compression32', CASE WHEN sc.compression_kbps IS NOT NULL OR sc.compression IS NOT NULL THEN coalesce(sc.compression_kbps IS NOT NULL, false) END),
			('compression64', CASE WHEN sc.compression_kbps IS NOT NULL OR sc.compression IS NOT NULL THEN sc.compression_kbps = 64 END), ('bass', sc.bass)) AS p(part, ok)
		WHERE ($1 = '' OR sc.device = $1)
		GROUP BY p.part`, device)
	if err != nil {
		s.internal(w, err)
		return
	}
	byPart := map[string]setupPartRate{}
	for rrows.Next() {
		var p setupPartRate
		if err := rrows.Scan(&p.Part, &p.Ran, &p.Passed); err != nil {
			rrows.Close()
			s.internal(w, err)
			return
		}
		byPart[p.Part] = p
	}
	rrows.Close()
	for _, part := range []string{"stereo", "headphones", "compression32", "compression64", "bass"} {
		p := byPart[part]
		p.Part = part
		rates = append(rates, p)
	}

	devices := map[string]int{}
	dvrows, err := s.db.Query(ctx, `SELECT device, count(*) FROM setup_checks GROUP BY device`)
	if err != nil {
		s.internal(w, err)
		return
	}
	for dvrows.Next() {
		var d string
		var n int
		if err := dvrows.Scan(&d, &n); err != nil {
			dvrows.Close()
			s.internal(w, err)
			return
		}
		devices[d] = n
	}
	dvrows.Close()

	rows, err := s.db.Query(ctx, `SELECT sc.id::text, u.username, u.kind, sc.created_at, sc.valid_until, sc.device,
			sc.stereo, sc.headphones, sc.compression, sc.compression_kbps, sc.bass,
			(SELECT count(*) FROM battles b WHERE b.setup_check = sc.id AND b.voted_at IS NOT NULL),
			(SELECT max(voted_at) FROM battles b WHERE b.setup_check = sc.id),
			sc.user_agent
		FROM setup_checks sc JOIN users u ON u.id = sc.user_id
		WHERE ($1 = '' OR sc.device = $1)
		ORDER BY sc.created_at DESC LIMIT $2 OFFSET $3`, device, per, (page-1)*per)
	if err != nil {
		s.internal(w, err)
		return
	}
	defer rows.Close()
	out := []adminSetupCheck{}
	for rows.Next() {
		var c adminSetupCheck
		if err := rows.Scan(&c.ID, &c.User, &c.Kind, &c.CreatedAt, &c.ValidUntil, &c.Device,
			&c.Stereo, &c.Headphones, &c.Compression, &c.CompressionKbps, &c.Bass, &c.Votes, &c.LastVoteAt, &c.UserAgent); err != nil {
			s.internal(w, err)
			return
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"checks": out, "page": page, "per": per, "total": total, "rates": rates, "devices": devices,
	})
}
