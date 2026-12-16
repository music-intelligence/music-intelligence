package server

import (
	"encoding/json"
	"net/http"
	"time"
)

// A benchmark's rating history: every recompute of its family board is kept
// (leaderboards rows are never overwritten), so the ranking at any moment is
// the board computed then, from the votes counted then. At most historyPoints
// boards are returned, the last one of each equal slice of time, so a busy
// benchmark's answer stays small.
const historyPoints = 160

type historyRow struct {
	System string   `json:"system"`
	Rating *float64 `json:"rating"`
	CILow  *float64 `json:"ci_low,omitempty"`
	CIHigh *float64 `json:"ci_high,omitempty"`
	Rank   *int     `json:"rank"`
}

type historyPoint struct {
	At    time.Time    `json:"at"`
	Votes int          `json:"votes"`
	Rows  []historyRow `json:"rows"`
}

// getFamilyHistory: GET /api/families/{slug}/history.
func (s *Server) getFamilyHistory(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var code string
	err := s.db.QueryRow(ctx, `SELECT code FROM families WHERE slug = $1 OR lower(code) = lower($1)`, r.PathValue("slug")).Scan(&code)
	if isNotFound(err) {
		writeErr(w, http.StatusNotFound, "not_found", "No such benchmark.")
		return
	} else if err != nil {
		s.internal(w, err)
		return
	}
	rows, err := s.db.Query(ctx, `
		WITH b AS (
			SELECT computed_at, votes, rows FROM leaderboards
			WHERE family_code = $1 AND judges = 'human' AND votes > 0
		), span AS (
			SELECT min(computed_at) AS lo, greatest(extract(epoch FROM max(computed_at) - min(computed_at)), 1) / $2 AS step FROM b
		)
		SELECT DISTINCT ON (floor(extract(epoch FROM b.computed_at - span.lo) / span.step)) b.computed_at, b.votes, b.rows
		FROM b, span
		ORDER BY floor(extract(epoch FROM b.computed_at - span.lo) / span.step), b.computed_at DESC`, code, historyPoints)
	if err != nil {
		s.internal(w, err)
		return
	}
	points := []historyPoint{}
	seen := map[string]bool{}
	ids := []string{}
	for rows.Next() {
		var p historyPoint
		var raw json.RawMessage
		if err := rows.Scan(&p.At, &p.Votes, &raw); err != nil {
			rows.Close()
			s.internal(w, err)
			return
		}
		if err := json.Unmarshal(raw, &p.Rows); err != nil {
			rows.Close()
			s.internal(w, err)
			return
		}
		rated := p.Rows[:0]
		for _, x := range p.Rows {
			if x.Rating == nil {
				continue
			}
			rated = append(rated, x)
			if !seen[x.System] {
				seen[x.System] = true
				ids = append(ids, x.System)
			}
		}
		p.Rows = rated
		points = append(points, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		s.internal(w, err)
		return
	}
	systems, err := s.systemsByID(ctx, ids)
	if err != nil {
		s.internal(w, err)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=60")
	writeJSON(w, http.StatusOK, map[string]any{"points": points, "systems": systems})
}
