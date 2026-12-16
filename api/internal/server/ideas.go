package server

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
)

// Ideas (/ideas): what people would like Music Intelligence to build next. Anyone can read
// them; anyone with an account (a guest one is enough) can post one and upvote
// others; the Music Intelligence team sets each idea's status and may add a short note.

const (
	ideaTitleMin   = 4
	ideaTitleMax   = 100
	ideaBodyMax    = 2000
	ideaNoteMax    = 600
	limitIdeas     = 10  // ideas posted per hour, per client
	limitIdeaVotes = 240 // votes cast or taken back per hour, per client
)

var ideaAreas = map[string]bool{"battles": true, "benchmarks": true, "catalog": true, "site": true, "data": true, "community": true}
var ideaStatuses = map[string]bool{"open": true, "planned": true, "building": true, "done": true, "declined": true}

type idea struct {
	ID        int64      `json:"id"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	Area      string     `json:"area"`
	Status    string     `json:"status"`
	Note      string     `json:"note,omitempty"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	Votes     int        `json:"votes"`
	Voted     bool       `json:"voted"`
	Mine      bool       `json:"mine"`
	Author    chatAuthor `json:"author"`
}

const ideaSelect = `SELECT i.id, i.title, i.body, i.area, i.status, i.note, i.created_at, i.updated_at,
	(SELECT count(*) FROM idea_votes v WHERE v.idea_id = i.id),
	coalesce((SELECT true FROM idea_votes v WHERE v.idea_id = i.id AND v.user_id = $1), false),
	coalesce(i.user_id = $1, false),
	u.username, u.display_name, u.avatar_key, u.kind, u.is_admin
	FROM ideas i JOIN users u ON u.id = i.user_id`

func (s *Server) scanIdeas(r *http.Request, where string, args ...any) ([]idea, error) {
	rows, err := s.db.Query(r.Context(), ideaSelect+" "+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []idea{}
	for rows.Next() {
		var i idea
		var avatar *string
		if err := rows.Scan(&i.ID, &i.Title, &i.Body, &i.Area, &i.Status, &i.Note, &i.CreatedAt, &i.UpdatedAt,
			&i.Votes, &i.Voted, &i.Mine, &i.Author.Username, &i.Author.Name, &avatar, &i.Author.Kind, &i.Author.Admin); err != nil {
			return nil, err
		}
		i.Author.AvatarURL = avatarFor(avatar, nil)
		out = append(out, i)
	}
	return out, rows.Err()
}

// viewerID: the signed-in user's id, or nil for a visitor (who still sees every idea).
func (s *Server) viewerID(r *http.Request) any {
	if u, _ := s.currentUser(r); u != nil {
		return u.ID
	}
	return nil
}

// listIdeas: every idea with its votes, newest first (the page sorts and filters).
func (s *Server) listIdeas(w http.ResponseWriter, r *http.Request) {
	ideas, err := s.scanIdeas(r, "ORDER BY i.created_at DESC", s.viewerID(r))
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ideas": ideas})
}

func (s *Server) oneIdea(r *http.Request, id int64, viewer string) (*idea, error) {
	list, err := s.scanIdeas(r, "WHERE i.id = $2", viewer, id)
	if err != nil || len(list) == 0 {
		return nil, err
	}
	return &list[0], nil
}

// cleanIdeaText: control characters out, runs of blank lines folded; a title is one line.
func cleanIdeaText(in string, oneLine bool) string {
	in = strings.ReplaceAll(in, "\r\n", "\n")
	var b strings.Builder
	for _, r := range in {
		switch {
		case r == '\n' && !oneLine:
			b.WriteRune(r)
		case r == '‍':
			b.WriteRune(r)
		case unicode.IsControl(r) || unicode.Is(unicode.Cf, r):
			b.WriteRune(' ')
		default:
			b.WriteRune(r)
		}
	}
	if oneLine {
		return strings.Join(strings.Fields(b.String()), " ")
	}
	lines := strings.Split(b.String(), "\n")
	out := make([]string, 0, len(lines))
	blank := 0
	for _, l := range lines {
		l = strings.TrimRight(l, " \t")
		if strings.TrimSpace(l) == "" {
			blank++
			if blank > 1 {
				continue
			}
		} else {
			blank = 0
		}
		out = append(out, l)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func (s *Server) postIdea(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	if u.Kind == "service" {
		writeErr(w, http.StatusForbidden, "forbidden", "AI judges can't post ideas.")
		return
	}
	var in struct {
		Title string `json:"title"`
		Body  string `json:"body"`
		Area  string `json:"area"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "That request could not be read.")
		return
	}
	title, body := cleanIdeaText(in.Title, true), cleanIdeaText(in.Body, false)
	switch n := utf8.RuneCountInString(title); {
	case n < ideaTitleMin:
		writeErr(w, http.StatusBadRequest, "bad_title", "Give the idea a short title.")
		return
	case n > ideaTitleMax:
		writeErr(w, http.StatusBadRequest, "bad_title", "Keep the title to 100 characters.")
		return
	}
	if utf8.RuneCountInString(body) > ideaBodyMax {
		writeErr(w, http.StatusBadRequest, "bad_body", "Keep the description to 2,000 characters.")
		return
	}
	if !ideaAreas[in.Area] {
		writeErr(w, http.StatusBadRequest, "bad_area", "Pick what the idea is about.")
		return
	}
	if !s.allow(w, r, "idea", limitIdeas, time.Hour) {
		return
	}
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		s.internal(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	var id int64
	err = tx.QueryRow(r.Context(), `INSERT INTO ideas (user_id, title, body, area) VALUES ($1, $2, $3, $4) RETURNING id`,
		u.ID, title, body, in.Area).Scan(&id)
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		// The same title exists: point to it, so the vote goes there.
		var existing int64
		_ = s.db.QueryRow(r.Context(), `SELECT id FROM ideas WHERE lower(title) = lower($1)`, title).Scan(&existing)
		writeJSON(w, http.StatusConflict, map[string]any{"error": "That idea is already here: give it your vote instead.", "code": "duplicate", "id": existing})
		return
	} else if err != nil {
		s.internal(w, err)
		return
	}
	// Your own idea starts with your vote.
	if _, err := tx.Exec(r.Context(), `INSERT INTO idea_votes (idea_id, user_id) VALUES ($1, $2)`, id, u.ID); err != nil {
		s.internal(w, err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		s.internal(w, err)
		return
	}
	i, err := s.oneIdea(r, id, u.ID)
	if err != nil || i == nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, i)
}

func ideaID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil && id > 0
}

// voteIdea sets your vote on an idea: {"vote": true} to upvote, false to take it back.
func (s *Server) voteIdea(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	id, ok := ideaID(r)
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "No such idea.")
		return
	}
	if u.Kind == "service" {
		writeErr(w, http.StatusForbidden, "forbidden", "AI judges can't vote on ideas.")
		return
	}
	var in struct {
		Vote bool `json:"vote"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "That request could not be read.")
		return
	}
	if !s.allow(w, r, "ideavote", limitIdeaVotes, time.Hour) {
		return
	}
	var err error
	if in.Vote {
		_, err = s.db.Exec(r.Context(), `INSERT INTO idea_votes (idea_id, user_id) SELECT id, $2 FROM ideas WHERE id = $1 ON CONFLICT DO NOTHING`, id, u.ID)
	} else {
		_, err = s.db.Exec(r.Context(), `DELETE FROM idea_votes WHERE idea_id = $1 AND user_id = $2`, id, u.ID)
	}
	if err != nil {
		s.internal(w, err)
		return
	}
	i, err := s.oneIdea(r, id, u.ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	if i == nil {
		writeErr(w, http.StatusNotFound, "not_found", "No such idea.")
		return
	}
	writeJSON(w, http.StatusOK, i)
}

// updateIdea: the Music Intelligence team sets an idea's status and its note.
func (s *Server) updateIdea(w http.ResponseWriter, r *http.Request) {
	id, ok := ideaID(r)
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "No such idea.")
		return
	}
	var in struct {
		Status *string `json:"status"`
		Note   *string `json:"note"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "That request could not be read.")
		return
	}
	if in.Status != nil && !ideaStatuses[*in.Status] {
		writeErr(w, http.StatusBadRequest, "bad_status", "Unknown status.")
		return
	}
	var note *string
	if in.Note != nil {
		n := cleanIdeaText(*in.Note, false)
		if utf8.RuneCountInString(n) > ideaNoteMax {
			writeErr(w, http.StatusBadRequest, "bad_note", "Keep the note to 600 characters.")
			return
		}
		note = &n
	}
	tag, err := s.db.Exec(r.Context(), `UPDATE ideas SET status = coalesce($2, status), note = coalesce($3, note), updated_at = now() WHERE id = $1`,
		id, in.Status, note)
	if err != nil {
		s.internal(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		writeErr(w, http.StatusNotFound, "not_found", "No such idea.")
		return
	}
	i, err := s.oneIdea(r, id, userFrom(r).ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, i)
}

// deleteIdea: its author can take it down while nobody else has voted for it; the team, always.
func (s *Server) deleteIdea(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	id, ok := ideaID(r)
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "No such idea.")
		return
	}
	var owner string
	var others int
	err := s.db.QueryRow(r.Context(), `SELECT user_id, (SELECT count(*) FROM idea_votes v WHERE v.idea_id = i.id AND v.user_id <> i.user_id)
		FROM ideas i WHERE id = $1`, id).Scan(&owner, &others)
	if isNotFound(err) {
		writeErr(w, http.StatusNotFound, "not_found", "No such idea.")
		return
	} else if err != nil {
		s.internal(w, err)
		return
	}
	switch {
	case u.Admin:
	case owner != u.ID:
		writeErr(w, http.StatusForbidden, "forbidden", "Only its author can remove an idea.")
		return
	case others > 0:
		writeErr(w, http.StatusConflict, "has_votes", "Others have voted for it, so it stays. Ask the Music Intelligence team if it should go.")
		return
	}
	if _, err := s.db.Exec(r.Context(), `DELETE FROM ideas WHERE id = $1`, id); err != nil {
		s.internal(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
