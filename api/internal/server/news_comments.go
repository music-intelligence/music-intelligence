package server

import (
	"github.com/jackc/pgx/v5"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// The discussion under each News story (/news/{slug}#discussion) and each posted link
// (/news/links/{id}). Anyone can read it;
// registered judges post (not guests, whose accounts are cheap, nor AI judges). A
// comment is the author's own Markdown, drawn by the web app like a chat message.
// The author or an admin can remove one: it stays as "removed" so the thread still reads.

type newsComment struct {
	ID        int64       `json:"id"`
	Author    *chatAuthor `json:"author"`
	Body      string      `json:"body"`
	CreatedAt time.Time   `json:"createdAt"`
	Deleted   bool        `json:"deleted,omitempty"`
}

// newsCommentsPerMinute: how many comments one account may post in a minute.
const newsCommentsPerMinute = 4

// newsIDBySlug: a published story's id.
func (s *Server) newsIDBySlug(r *http.Request) (int64, error) {
	var id int64
	err := s.db.QueryRow(r.Context(), `SELECT n.id FROM news n WHERE n.slug = $1 AND `+newsPublished, r.PathValue("slug")).Scan(&id)
	return id, err
}

// A thread: what a comment belongs to, a story (news_id) or a posted link (link_id).
type thread struct {
	col  string // news_id or link_id; never from the request
	id   int64
	what string // for messages: "story" or "link"
}

// storyThread: the thread of the published story at {slug}.
func (s *Server) storyThread(r *http.Request) (thread, error) {
	id, err := s.newsIDBySlug(r)
	return thread{"news_id", id, "story"}, err
}

// linkThread: the thread of the posted link at {id}.
func (s *Server) linkThread(r *http.Request) (thread, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err == nil {
		err = s.db.QueryRow(r.Context(), `SELECT id FROM news_links WHERE id = $1 AND deleted_at IS NULL`, id).Scan(&id)
	} else {
		err = pgx.ErrNoRows
	}
	return thread{"link_id", id, "link"}, err
}

// listComments: GET …/comments, oldest first, for the thread find gives.
func (s *Server) listComments(find func(*http.Request) (thread, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { s.listThread(w, r, find) }
}

// postComment: POST …/comments {body}, to the thread find gives.
func (s *Server) postComment(find func(*http.Request) (thread, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { s.postThread(w, r, find) }
}

func (s *Server) listThread(w http.ResponseWriter, r *http.Request, find func(*http.Request) (thread, error)) {
	t, err := find(r)
	if isNotFound(err) {
		writeErr(w, http.StatusNotFound, "not_found", "No such "+t.what+".")
		return
	} else if err != nil {
		s.internal(w, err)
		return
	}
	rows, err := s.db.Query(r.Context(), `SELECT c.id, c.body, c.created_at, c.deleted_at IS NOT NULL,
		u.username, u.display_name, u.avatar_key, u.kind, u.is_admin
		FROM news_comments c JOIN users u ON u.id = c.user_id WHERE c.`+t.col+` = $1 ORDER BY c.id LIMIT 500`, t.id)
	if err != nil {
		s.internal(w, err)
		return
	}
	defer rows.Close()
	items := []newsComment{}
	for rows.Next() {
		var c newsComment
		var a chatAuthor
		var name, avatar *string
		if err := rows.Scan(&c.ID, &c.Body, &c.CreatedAt, &c.Deleted, &a.Username, &name, &avatar, &a.Kind, &a.Admin); err != nil {
			s.internal(w, err)
			return
		}
		if name != nil {
			a.Name = *name
		}
		a.AvatarURL = avatarFor(avatar, nil)
		c.Author = &a
		if c.Deleted {
			c.Body = ""
		}
		items = append(items, c)
	}
	if err := rows.Err(); err != nil {
		s.internal(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) postThread(w http.ResponseWriter, r *http.Request, find func(*http.Request) (thread, error)) {
	u := userFrom(r)
	if u.Kind != "person" {
		writeErr(w, http.StatusForbidden, "join_to_comment", "Join Music Intelligence to take part in the discussion.")
		return
	}
	var in struct {
		Body string `json:"body"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "That request could not be read.")
		return
	}
	in.Body = strings.TrimSpace(strings.ReplaceAll(in.Body, "\r\n", "\n"))
	if in.Body == "" || utf8.RuneCountInString(in.Body) > 2000 {
		writeErr(w, http.StatusBadRequest, "bad_comment", "A comment is 1 to 2,000 characters.")
		return
	}
	t, err := find(r)
	if isNotFound(err) {
		writeErr(w, http.StatusNotFound, "not_found", "No such "+t.what+".")
		return
	} else if err != nil {
		s.internal(w, err)
		return
	}
	var recent int
	if err := s.db.QueryRow(r.Context(), `SELECT count(*) FROM news_comments WHERE user_id = $1 AND created_at > now() - interval '1 minute'`, u.ID).Scan(&recent); err != nil {
		s.internal(w, err)
		return
	}
	if recent >= newsCommentsPerMinute {
		writeErr(w, http.StatusTooManyRequests, "slow_down", "That's a lot of comments at once: wait a minute.")
		return
	}
	c := newsComment{Body: in.Body}
	if err := s.db.QueryRow(r.Context(), `INSERT INTO news_comments (`+t.col+`, user_id, body) VALUES ($1, $2, $3) RETURNING id, created_at`,
		t.id, u.ID, in.Body).Scan(&c.ID, &c.CreatedAt); err != nil {
		s.internal(w, err)
		return
	}
	a := authorOf(u)
	c.Author = &a
	s.cache.forget() // the comment counts in lists
	writeJSON(w, http.StatusOK, c)
}

// deleteNewsComment: DELETE /api/news/comments/{id}, by its author or an admin.
func (s *Server) deleteNewsComment(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusNotFound, "not_found", "No such comment.")
		return
	}
	tag, err := s.db.Exec(r.Context(), `UPDATE news_comments SET deleted_at = now(), deleted_by = $2
		WHERE id = $1 AND deleted_at IS NULL AND (user_id = $2 OR $3)`, id, u.ID, u.Admin)
	if err != nil {
		s.internal(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		writeErr(w, http.StatusNotFound, "not_found", "No such comment, or it is not yours to remove.")
		return
	}
	s.cache.forget()
	w.WriteHeader(http.StatusNoContent)
}
