package server

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Links for News (/news/links): judges post what they found about music AI, a URL with a
// line on why it matters, and vote for others, as on Hacker News. The best rise; an editor
// turns one into a story, writing it or having a model draft it for review (news_draft.go).
// Votes pick what's worth covering, never what's published: a story still meets the News
// rules and is checked by a person. When it is published, the link is covered and its
// poster is credited on the story and earns XP.

const (
	limitNewsLinks     = 10  // links posted a day, per account
	limitNewsLinkVotes = 240 // votes cast or taken back an hour, per account
	newsLinkNoteMax    = 600
	newsLinkTitleMax   = 200
	// xpNewsLead: what a judge earns when a link they posted becomes a story.
	xpNewsLead = 50
)

type newsLinkStory struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

type newsLinkItem struct {
	ID        int64          `json:"id"`
	URL       string         `json:"url"`
	Title     string         `json:"title"`
	Site      string         `json:"site"`
	Note      string         `json:"note,omitempty"`
	Status    string         `json:"status"` // open | drafted | covered | passed
	Votes     int            `json:"votes"`
	Voted     bool           `json:"voted"`
	Mine      bool           `json:"mine"`
	Comments  int            `json:"comments"`
	CreatedAt time.Time      `json:"createdAt"`
	Author    chatAuthor     `json:"author"`
	Story     *newsLinkStory `json:"story,omitempty"` // the published story it became
	// For editors only: the model's view of whether it is news, and the draft it made.
	AINote string `json:"aiNote,omitempty"`
	NewsID *int64 `json:"newsId,omitempty"`
}

// The rank of an open link: its votes, sinking with age in hours (gravity 1.6, as on Hacker News).
const newsLinkScore = `(SELECT count(*) FROM news_link_votes v WHERE v.link_id = l.id)
	/ power(extract(epoch FROM now() - l.created_at) / 3600 + 2, 1.6)`

const newsLinkSelect = `SELECT l.id, l.url, l.title, l.site, l.note, l.status, l.created_at,
	(SELECT count(*) FROM news_link_votes v WHERE v.link_id = l.id),
	coalesce((SELECT true FROM news_link_votes v WHERE v.link_id = l.id AND v.user_id = $1), false),
	coalesce(l.user_id = $1, false),
	(SELECT count(*) FROM news_comments c WHERE c.link_id = l.id AND c.deleted_at IS NULL),
	u.username, u.display_name, u.avatar_key, u.kind, u.is_admin,
	n.slug, n.title, l.ai_note, l.news_id
	FROM news_links l JOIN users u ON u.id = l.user_id
	LEFT JOIN news n ON n.id = l.news_id AND n.status = 'published' AND n.published_at <= now()`

func (s *Server) scanNewsLinks(ctx context.Context, editor bool, query string, args ...any) ([]newsLinkItem, error) {
	rows, err := s.db.Query(ctx, newsLinkSelect+" "+query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []newsLinkItem{}
	for rows.Next() {
		var l newsLinkItem
		var name, avatar, slug, title *string
		if err := rows.Scan(&l.ID, &l.URL, &l.Title, &l.Site, &l.Note, &l.Status, &l.CreatedAt, &l.Votes, &l.Voted, &l.Mine, &l.Comments,
			&l.Author.Username, &name, &avatar, &l.Author.Kind, &l.Author.Admin, &slug, &title, &l.AINote, &l.NewsID); err != nil {
			return nil, err
		}
		if name != nil {
			l.Author.Name = *name
		}
		l.Author.AvatarURL = avatarFor(avatar, nil)
		if slug != nil && l.Status == "covered" {
			l.Story = &newsLinkStory{Slug: *slug, Title: deref(title)}
		}
		if !editor {
			l.AINote, l.NewsID = "", nil
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *Server) oneNewsLink(ctx context.Context, id int64, viewer any, editor bool) (*newsLinkItem, error) {
	ls, err := s.scanNewsLinks(ctx, editor, `WHERE l.id = $2 AND l.deleted_at IS NULL`, viewer, id)
	if err != nil || len(ls) == 0 {
		return nil, err
	}
	return &ls[0], nil
}

// listNewsLinks: GET /api/links?sort=top|new&offset=. Top ranks the last month's open
// links by votes and age; New lists every link, newest first.
func (s *Server) listNewsLinks(w http.ResponseWriter, r *http.Request) {
	limit, offset := 30, 0
	if n, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && n > 0 && n <= 100 {
		limit = n
	}
	if n, err := strconv.Atoi(r.URL.Query().Get("offset")); err == nil && n >= 0 {
		offset = n
	}
	where := `WHERE l.deleted_at IS NULL AND l.status <> 'passed' AND l.created_at > now() - interval '30 days'
		ORDER BY ` + newsLinkScore + ` DESC, l.id DESC`
	if r.URL.Query().Get("sort") == "new" {
		where = `WHERE l.deleted_at IS NULL ORDER BY l.created_at DESC, l.id DESC`
	}
	items, err := s.scanNewsLinks(r.Context(), false, where+` LIMIT $2 OFFSET $3`, s.viewerID(r), limit+1, offset)
	if err != nil {
		s.internal(w, err)
		return
	}
	more := len(items) > limit
	if more {
		items = items[:limit]
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "more": more})
}

func newsLinkID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil
}

// getNewsLink: GET /api/links/{id}.
func (s *Server) getNewsLink(w http.ResponseWriter, r *http.Request) {
	id, ok := newsLinkID(r)
	var l *newsLinkItem
	var err error
	if ok {
		l, err = s.oneNewsLink(r.Context(), id, s.viewerID(r), false)
	}
	if err != nil {
		s.internal(w, err)
		return
	}
	if l == nil {
		writeErr(w, http.StatusNotFound, "not_found", "No such link.")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, l)
}

// Query parameters that only say where a click came from.
var trackingParams = []string{"fbclid", "gclid", "mc_cid", "mc_eid", "igshid", "ref", "ref_src", "si", "s"}

// newsLinkKey: an address without what varies between two posts of the same page.
func newsLinkKey(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	q := u.Query()
	for k := range q {
		if strings.HasPrefix(strings.ToLower(k), "utm_") || slices.Contains(trackingParams, strings.ToLower(k)) {
			q.Del(k)
		}
	}
	path := strings.TrimRight(u.EscapedPath(), "/")
	key := host + path
	if enc := q.Encode(); enc != "" {
		key += "?" + enc
	}
	return key
}

// postNewsLink: POST /api/links {url, title?, note?}. Registered judges only. Without a
// title, the page's own is used. The same page posted again counts as a vote for it.
func (s *Server) postNewsLink(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	if u.Kind != "person" {
		writeErr(w, http.StatusForbidden, "join_to_post", "Join Music Intelligence to post links.")
		return
	}
	var in struct {
		URL   string `json:"url"`
		Title string `json:"title"`
		Note  string `json:"note"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "That request could not be read.")
		return
	}
	in.URL = strings.TrimSpace(in.URL)
	in.Title = clipLine(in.Title, newsLinkTitleMax+1)
	in.Note = strings.TrimSpace(strings.ReplaceAll(in.Note, "\r\n", "\n"))
	pu, err := url.Parse(in.URL)
	switch {
	case !webURL(in.URL) || err != nil:
		writeErr(w, http.StatusBadRequest, "bad_url", "That isn't a web address (https://…).")
		return
	case s.ownSite(pu.Hostname()):
		writeErr(w, http.StatusBadRequest, "own_site", "News covers what happens outside Music Intelligence: post a link to somewhere else.")
		return
	case utf8.RuneCountInString(in.Title) > newsLinkTitleMax:
		writeErr(w, http.StatusBadRequest, "bad_title", "A title is at most 200 characters.")
		return
	case utf8.RuneCountInString(in.Note) > newsLinkNoteMax:
		writeErr(w, http.StatusBadRequest, "bad_note", "A note is at most 600 characters.")
		return
	}
	key := newsLinkKey(in.URL)
	var existing int64
	err = s.db.QueryRow(r.Context(), `SELECT id FROM news_links WHERE url_key = $1 AND deleted_at IS NULL`, key).Scan(&existing)
	if err == nil {
		// Posted before: a vote for it instead.
		if _, err := s.db.Exec(r.Context(), `INSERT INTO news_link_votes (link_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, existing, u.ID); err != nil {
			s.internal(w, err)
			return
		}
		l, err := s.oneNewsLink(r.Context(), existing, u.ID, false)
		if err != nil || l == nil {
			s.internal(w, errors.Join(err, errors.New("link vanished")))
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"link": l, "duplicate": true})
		return
	} else if !isNotFound(err) {
		s.internal(w, err)
		return
	}
	if !s.allow(w, r, "newslink", limitNewsLinks, 24*time.Hour) {
		return
	}
	site := strings.TrimPrefix(strings.ToLower(pu.Hostname()), "www.")
	if in.Title == "" {
		// The page's own title and site name, as the chat's link previews read them.
		ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
		p, err := s.links.lookup(ctx, in.URL)
		cancel()
		if errors.Is(err, errUnsafe) {
			writeErr(w, http.StatusBadRequest, "bad_url", "That page can't be posted here.")
			return
		}
		if err == nil && p != nil {
			if in.Title == "" {
				in.Title = p.Title
			}
			if p.Site != "" {
				site = p.Site
			}
		}
	}
	if utf8.RuneCountInString(in.Title) < 4 {
		writeErr(w, http.StatusBadRequest, "need_title", "We couldn't read that page's title: add one.")
		return
	}
	in.Title = clipLine(in.Title, newsLinkTitleMax)
	site = clipLine(site, 80)
	var id int64
	if err := s.db.QueryRow(r.Context(), `INSERT INTO news_links (user_id, url, url_key, title, site, note) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		u.ID, in.URL, key, in.Title, site, in.Note).Scan(&id); err != nil {
		s.internal(w, err)
		return
	}
	// A poster votes for their own link, as on Hacker News.
	if _, err := s.db.Exec(r.Context(), `INSERT INTO news_link_votes (link_id, user_id) VALUES ($1, $2)`, id, u.ID); err != nil {
		s.internal(w, err)
		return
	}
	l, err := s.oneNewsLink(r.Context(), id, u.ID, false)
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"link": l, "duplicate": false})
}

// ownSite: whether a host is Music Intelligence itself.
func (s *Server) ownSite(host string) bool {
	host = strings.TrimPrefix(strings.ToLower(host), "www.")
	if host == "musicintelligence.xyz" || strings.HasSuffix(host, ".musicintelligence.xyz") {
		return true
	}
	if pu, err := url.Parse(s.cfg.PublicURL); err == nil && pu.Hostname() != "" && pu.Hostname() != "localhost" {
		return host == strings.TrimPrefix(strings.ToLower(pu.Hostname()), "www.")
	}
	return false
}

// voteNewsLink: POST /api/links/{id}/vote {vote}. Registered judges only.
func (s *Server) voteNewsLink(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	id, ok := newsLinkID(r)
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "No such link.")
		return
	}
	if u.Kind != "person" {
		writeErr(w, http.StatusForbidden, "join_to_vote", "Join Music Intelligence to vote on links.")
		return
	}
	var in struct {
		Vote bool `json:"vote"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "That request could not be read.")
		return
	}
	if !s.allow(w, r, "newslinkvote", limitNewsLinkVotes, time.Hour) {
		return
	}
	var err error
	if in.Vote {
		_, err = s.db.Exec(r.Context(), `INSERT INTO news_link_votes (link_id, user_id) SELECT id, $2 FROM news_links WHERE id = $1 AND deleted_at IS NULL ON CONFLICT DO NOTHING`, id, u.ID)
	} else {
		_, err = s.db.Exec(r.Context(), `DELETE FROM news_link_votes WHERE link_id = $1 AND user_id = $2`, id, u.ID)
	}
	if err != nil {
		s.internal(w, err)
		return
	}
	l, err := s.oneNewsLink(r.Context(), id, u.ID, false)
	if err != nil {
		s.internal(w, err)
		return
	}
	if l == nil {
		writeErr(w, http.StatusNotFound, "not_found", "No such link.")
		return
	}
	writeJSON(w, http.StatusOK, l)
}

// deleteNewsLink: DELETE /api/links/{id}. Its poster may take it back while it is still
// open; an admin may remove any.
func (s *Server) deleteNewsLink(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	id, _ := newsLinkID(r)
	tag, err := s.db.Exec(r.Context(), `UPDATE news_links SET deleted_at = now()
		WHERE id = $1 AND deleted_at IS NULL AND ($3 OR (user_id = $2 AND status = 'open'))`, id, u.ID, u.Admin)
	if err != nil {
		s.internal(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		writeErr(w, http.StatusNotFound, "not_found", "No such link, or it can't be taken back now.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ── editors ──────────────────────────────────────────────────

// adminNewsLinks: GET /api/admin/news/links. The queue: open and drafted links, best first,
// with the model's notes; then the latest passed and covered, for reference.
func (s *Server) adminNewsLinks(w http.ResponseWriter, r *http.Request) {
	queue, err := s.scanNewsLinks(r.Context(), true, `WHERE l.deleted_at IS NULL AND l.status IN ('open', 'drafted')
		AND l.created_at > now() - interval '30 days' ORDER BY `+newsLinkScore+` DESC, l.id DESC LIMIT 60`, userFrom(r).ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	done, err := s.scanNewsLinks(r.Context(), true, `WHERE l.deleted_at IS NULL AND l.status IN ('covered', 'passed')
		ORDER BY l.created_at DESC LIMIT 20`, userFrom(r).ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"queue": queue, "done": done, "drafting": s.drafter != nil})
}

// adminSetNewsLink: PATCH /api/admin/news/links/{id} {status: open|passed}: pass on a link, or
// take it back into the queue.
func (s *Server) adminSetNewsLink(w http.ResponseWriter, r *http.Request) {
	id, _ := newsLinkID(r)
	var in struct {
		Status string `json:"status"`
	}
	if err := readJSON(r, &in); err != nil || (in.Status != "open" && in.Status != "passed") {
		writeErr(w, http.StatusBadRequest, "bad_request", "Set a link to open or passed.")
		return
	}
	tag, err := s.db.Exec(r.Context(), `UPDATE news_links SET status = $2 WHERE id = $1 AND deleted_at IS NULL AND status <> 'covered'`, id, in.Status)
	if err != nil {
		s.internal(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		writeErr(w, http.StatusNotFound, "not_found", "No such link, or it is already covered.")
		return
	}
	l, err := s.oneNewsLink(r.Context(), id, userFrom(r).ID, true)
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, l)
}

// leadStory ties a story to the link it came from (an editor writing it by hand).
func (s *Server) leadStory(ctx context.Context, newsID, linkID int64) error {
	_, err := s.db.Exec(ctx, `UPDATE news_links SET news_id = $1, status = CASE WHEN status = 'covered' THEN status ELSE 'drafted' END
		WHERE id = $2 AND deleted_at IS NULL`, newsID, linkID)
	return err
}

// creditLeads: once a story is published, the links it came from are covered and their
// posters earn XP (once per link).
func (s *Server) creditLeads(ctx context.Context, newsID int64) error {
	rows, err := s.db.Query(ctx, `UPDATE news_links l SET status = 'covered' FROM news n
		WHERE l.news_id = $1 AND n.id = l.news_id AND n.status = 'published' AND l.status <> 'covered' AND l.deleted_at IS NULL
		RETURNING l.id, l.user_id`, newsID)
	if err != nil {
		return err
	}
	type lead struct {
		id   int64
		user string
	}
	var leads []lead
	for rows.Next() {
		var l lead
		if err := rows.Scan(&l.id, &l.user); err != nil {
			rows.Close()
			return err
		}
		leads = append(leads, l)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, l := range leads {
		tag, err := s.db.Exec(ctx, `INSERT INTO xp_events (user_id, kind, amount, idempotency_key, rule_version, meta)
			VALUES ($1, 'news.lead', $2, $3, 1, jsonb_build_object('link', $4::bigint, 'news', $5::bigint))
			ON CONFLICT (idempotency_key) DO NOTHING`, l.user, xpNewsLead, "news.lead:"+strconv.FormatInt(l.id, 10), l.id, newsID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() > 0 {
			if _, err := s.db.Exec(ctx, `UPDATE users SET xp = xp + $2 WHERE id = $1`, l.user, xpNewsLead); err != nil {
				return err
			}
		}
	}
	return nil
}
