package server

// XP: experience points for judging (migration 0015). The rules for how much a
// vote earns live in the database function award_battle_xp, versioned with the
// migrations; this file adds levels and the Judges board. XP never changes a
// vote's weight, and nothing rewards agreeing with other judges.

import (
	"context"
	"net/http"
	"strings"
	"time"
)

// A level is reached at XP; names describe contribution, not expertise.
type level struct {
	XP    int
	Title string
}

// A vote earns 10–20 XP: level 2 takes a handful of battles, level 7 thousands.
var levels = []level{
	{0, "Newcomer"},
	{100, "Judge"},
	{300, "Regular judge"},
	{1000, "Seasoned judge"},
	{3000, "Senior judge"},
	{10000, "Master judge"},
	{30000, "Legendary judge"},
}

type xpInfo struct {
	Total int    `json:"total"`
	Level int    `json:"level"` // 1-based
	Title string `json:"title"`
	// The XP where this level starts and the next begins (nil at the top), for progress bars.
	From int  `json:"from"`
	Next *int `json:"next"`
}

func xpFor(total int) xpInfo {
	i := 0
	for i+1 < len(levels) && total >= levels[i+1].XP {
		i++
	}
	x := xpInfo{Total: total, Level: i + 1, Title: levels[i].Title, From: levels[i].XP}
	if i+1 < len(levels) {
		next := levels[i+1].XP
		x.Next = &next
	}
	return x
}

// awardBattleXP adds a voted battle's XP (idempotent) and returns how much it added.
func (s *Server) awardBattleXP(ctx context.Context, battleID string) (int, error) {
	var gained int
	err := s.db.QueryRow(ctx, `SELECT award_battle_xp($1)`, battleID).Scan(&gained)
	return gained, err
}

// ── the Judges board ─────────────────────────────────────────

type judgeRow struct {
	Rank      int     `json:"rank"`
	Username  string  `json:"username"`
	Name      string  `json:"name,omitempty"`
	AvatarURL *string `json:"avatarUrl"`
	Note      string  `json:"note,omitempty"`
	XP        int     `json:"xp"`      // in the period
	Battles   int     `json:"battles"` // judged in the period
	Level     xpInfo  `json:"level"`   // from all-time XP
}

var judgePeriods = map[string]time.Duration{"week": 7 * 24 * time.Hour, "month": 30 * 24 * time.Hour}

// judges: who judged most, by XP earned in the last 7 or 30 days or all time.
// People and AI judges are ranked apart; guests are not listed.
func (s *Server) judges(w http.ResponseWriter, r *http.Request) {
	period := r.URL.Query().Get("period")
	since := time.Time{}
	if d, ok := judgePeriods[period]; ok {
		since = time.Now().Add(-d)
	} else {
		period = "all"
	}
	board := func(kind string, limit int) ([]judgeRow, error) {
		rows, err := s.db.Query(r.Context(), `SELECT u.username, u.display_name, u.avatar_key, coalesce(u.note, ''), u.xp,
				sum(e.amount)::int AS gained, count(*) FILTER (WHERE e.kind = 'battle.judged')::int AS battles
			FROM xp_events e JOIN users u ON u.id = e.user_id
			WHERE u.kind = $1 AND e.created_at >= $2
			GROUP BY u.id HAVING sum(e.amount) > 0
			ORDER BY gained DESC, battles DESC, min(e.created_at) LIMIT $3`, kind, since, limit)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		out := []judgeRow{}
		for rows.Next() {
			var j judgeRow
			var avatar *string
			var total int
			if err := rows.Scan(&j.Username, &j.Name, &avatar, &j.Note, &total, &j.XP, &j.Battles); err != nil {
				return nil, err
			}
			if avatar != nil {
				u := mediaURL(*avatar)
				j.AvatarURL = &u
			}
			if kind != "service" {
				j.Note = ""
			}
			j.Level = xpFor(total)
			j.Rank = len(out) + 1
			out = append(out, j)
		}
		return out, rows.Err()
	}
	people, err := board("person", 100)
	if err != nil {
		s.internal(w, err)
		return
	}
	ai, err := board("service", 50)
	if err != nil {
		s.internal(w, err)
		return
	}
	// The whole period, not only the rows listed: how many people judged, and how many battles.
	var judgesN, battlesN int
	if err := s.db.QueryRow(r.Context(), `SELECT count(DISTINCT e.user_id), count(*) FILTER (WHERE e.kind = 'battle.judged')
		FROM xp_events e JOIN users u ON u.id = e.user_id WHERE u.kind = 'person' AND e.created_at >= $1`, since).Scan(&judgesN, &battlesN); err != nil {
		s.internal(w, err)
		return
	}
	levelList := make([]map[string]any, len(levels))
	for i, l := range levels {
		levelList[i] = map[string]any{"level": i + 1, "title": l.Title, "xp": l.XP}
	}
	writeJSON(w, http.StatusOK, map[string]any{"period": period, "people": people, "ai": ai, "levels": levelList,
		"totals": map[string]int{"judges": judgesN, "battles": battlesN}})
}

// ── one judge's own XP page ──────────────────────────────────

type xpEntry struct {
	At     time.Time `json:"at"`
	Kind   string    `json:"kind"`             // battle, or achievement.<code>
	Battle string    `json:"battle,omitempty"` // for battles
	Title  string    `json:"title,omitempty"`  // for achievements
	Base   int       `json:"base"`             // the vote's XP (battles), or the achievement's
	Bonus  int       `json:"bonus"`            // the listening bonus (battles)
}

type achievementStatus struct {
	achievementDef
	EarnedAt *time.Time `json:"earnedAt"`
	// For battle milestones not yet earned: how far along (votes so far, votes needed).
	Have int `json:"have,omitempty"`
	Need int `json:"need,omitempty"`
}

// myXP: GET /api/me/xp, the signed-in judge's level, recent XP, achievements
// (earned and still to earn) and standing.
func (s *Server) myXP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := userFrom(r)
	var total, votes, week, rank int
	err := s.db.QueryRow(ctx, `SELECT u.xp,
			(SELECT count(*) FROM battles WHERE user_id = u.id AND voted_at IS NOT NULL),
			(SELECT coalesce(sum(amount), 0) FROM xp_events WHERE user_id = u.id AND created_at >= now() - interval '7 days'),
			CASE WHEN u.kind = 'guest' THEN 0 ELSE (SELECT count(*) + 1 FROM users o WHERE o.kind = u.kind AND o.xp > u.xp) END
		FROM users u WHERE u.id = $1`, u.ID).Scan(&total, &votes, &week, &rank)
	if err != nil {
		s.internal(w, err)
		return
	}

	// The last 60 rewards, a battle's vote and listening bonus as one entry.
	rows, err := s.db.Query(ctx, `SELECT kind, amount, source_id::text, created_at FROM xp_events
		WHERE user_id = $1 ORDER BY created_at DESC, id DESC LIMIT 120`, u.ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	entries := []xpEntry{}
	byBattle := map[string]int{}
	for rows.Next() {
		var kind string
		var amount int
		var source *string
		var at time.Time
		if err := rows.Scan(&kind, &amount, &source, &at); err != nil {
			rows.Close()
			s.internal(w, err)
			return
		}
		if strings.HasPrefix(kind, "battle.") && source != nil {
			i, seen := byBattle[*source]
			if !seen {
				if len(entries) >= 60 {
					continue
				}
				i = len(entries)
				byBattle[*source] = i
				entries = append(entries, xpEntry{At: at, Kind: "battle", Battle: *source})
			}
			if kind == "battle.listening" {
				entries[i].Bonus += amount
			} else {
				entries[i].Base += amount
			}
			continue
		}
		if len(entries) >= 60 {
			continue
		}
		e := xpEntry{At: at, Kind: kind, Base: amount}
		if a, ok := achievementByCode(strings.TrimPrefix(kind, "achievement.")); ok {
			e.Title = a.Title
		}
		entries = append(entries, e)
	}
	rows.Close()

	earned, err := s.achievementsOf(ctx, u.ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	when := map[string]time.Time{}
	for _, a := range earned {
		when[a.Code] = a.EarnedAt
	}
	achievements := []achievementStatus{}
	for _, a := range achievementDefs {
		st := achievementStatus{achievementDef: a}
		if at, ok := when[a.Code]; ok {
			st.EarnedAt = &at
		} else {
			for _, m := range voteMilestones {
				if m.code == a.Code {
					st.Have, st.Need = votes, m.n
				}
			}
		}
		achievements = append(achievements, st)
	}

	levelList := make([]map[string]any, len(levels))
	for i, l := range levels {
		levelList[i] = map[string]any{"level": i + 1, "title": l.Title, "xp": l.XP}
	}
	out := map[string]any{"xp": xpFor(total), "votes": votes, "week": week, "entries": entries,
		"achievements": achievements, "levels": levelList, "kind": u.Kind}
	if rank > 0 {
		out["rank"] = rank
	}
	writeJSON(w, http.StatusOK, out)
}
