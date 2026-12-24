package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/text/unicode/norm"
)

// News (/news): the team's newspaper on music AI. Articles are longer pieces with a
// Markdown body; briefs are short news, usually with the source that reported it.
// Anyone can read what is published (a piece dated in the future appears then);
// the team writes, edits and publishes in /admin/news.

var newsSections = map[string]bool{"models": true, "research": true, "industry": true, "rights": true, "culture": true, "apps": true}

type newsItem struct {
	ID           int64    `json:"id"`
	Kind         string   `json:"kind"`
	Slug         string   `json:"slug"`
	Title        string   `json:"title"`
	Dek          string   `json:"dek"`
	Body         *string  `json:"body,omitempty"`
	Words        int      `json:"words"`
	Section      string   `json:"section"`
	SourceName   string   `json:"sourceName,omitempty"`
	SourceURL    string   `json:"sourceUrl,omitempty"`
	ImageURL     string   `json:"imageUrl,omitempty"`
	ImageCaption string   `json:"imageCaption,omitempty"`
	Related      []string `json:"related"`
	// Comments: how many are in its discussion (removed ones left out).
	Comments    int         `json:"comments"`
	Featured    bool        `json:"featured"`
	Status      string      `json:"status"`
	PublishedAt *time.Time  `json:"publishedAt"`
	UpdatedAt   time.Time   `json:"updatedAt"`
	Author      *chatAuthor `json:"author"`
	// Lead: the judge whose posted link the story came from, credited under it.
	Lead *newsLead `json:"lead,omitempty"`
	// ReviewNote: why a draft needs an editor; never on a published story.
	ReviewNote string `json:"reviewNote,omitempty"`
}

type newsLead struct {
	Link     int64  `json:"link"`
	Username string `json:"username"`
	Name     string `json:"name,omitempty"`
}

// newsCols: everything but the body, which only a single piece carries.
const newsCols = `n.id, n.kind, n.slug, n.title, n.dek,
	coalesce(array_length(regexp_split_to_array(trim(n.body), '\s+'), 1), 0) * (n.body <> '')::int,
	n.section, n.source_name, n.source_url, n.image_url, n.image_caption, n.related,
	(SELECT count(*) FROM news_comments c WHERE c.news_id = n.id AND c.deleted_at IS NULL), n.featured, n.status, n.published_at, n.updated_at,
	u.username, u.display_name, u.avatar_key, u.kind, u.is_admin,
	(SELECT json_build_object('link', l.id, 'username', lu.username, 'name', coalesce(lu.display_name, ''))
		FROM news_links l JOIN users lu ON lu.id = l.user_id WHERE l.news_id = n.id AND l.deleted_at IS NULL ORDER BY l.id LIMIT 1),
	CASE WHEN n.status = 'draft' THEN n.review_note ELSE '' END`

const newsFrom = ` FROM news n LEFT JOIN users u ON u.id = n.author_id`

// newsBriefMax: a brief's text and the line under it, together, so it reads whole in a list.
const newsBriefMax = 1000

// newsLink: a Markdown link, [words](address).
var newsLink = regexp.MustCompile(`\[([^\]]+)\]\([^)\s]+\)`)

// newsVisible: how long a text reads, counting a link's words but not its address,
// so linking what a story names never pushes it over the limit.
func newsVisible(s string) int { return utf8.RuneCountInString(newsLink.ReplaceAllString(s, "$1")) }

// published: what visitors may see.
const newsPublished = `n.status = 'published' AND n.published_at <= now()`

func scanNews(row interface{ Scan(...any) error }, withBody bool) (newsItem, error) {
	var n newsItem
	var username, name, avatar, kind *string
	var admin *bool
	var lead []byte
	dest := []any{&n.ID, &n.Kind, &n.Slug, &n.Title, &n.Dek, &n.Words, &n.Section, &n.SourceName, &n.SourceURL, &n.ImageURL, &n.ImageCaption, &n.Related, &n.Comments,
		&n.Featured, &n.Status, &n.PublishedAt, &n.UpdatedAt, &username, &name, &avatar, &kind, &admin, &lead, &n.ReviewNote}
	if withBody {
		dest = append(dest, &n.Body)
	}
	if err := row.Scan(dest...); err != nil {
		return n, err
	}
	if username != nil {
		a := chatAuthor{Username: *username, Kind: deref(kind), Admin: admin != nil && *admin}
		if name != nil {
			a.Name = *name
		}
		a.AvatarURL = avatarFor(avatar, nil)
		n.Author = &a
	}
	if len(lead) > 0 {
		var l newsLead
		if json.Unmarshal(lead, &l) == nil && l.Username != "" {
			n.Lead = &l
		}
	}
	return n, nil
}

// queryNews lists pieces. A brief comes whole, its short body included, so a list can show it
// without opening it; an article's body only comes with the article.
func (s *Server) queryNews(r *http.Request, where string, args ...any) ([]newsItem, error) {
	rows, err := s.db.Query(r.Context(), `SELECT `+newsCols+`, CASE WHEN n.kind = 'brief' AND n.body <> '' THEN n.body END`+newsFrom+` `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []newsItem{}
	for rows.Next() {
		n, err := scanNews(rows, true)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// listNews: GET /api/news?kind=article|brief&section=…&before=<RFC 3339>&limit=…, newest first.
func (s *Server) listNews(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	where := []string{newsPublished}
	args := []any{}
	arg := func(v any) string {
		args = append(args, v)
		return "$" + strconv.Itoa(len(args))
	}
	if k := q.Get("kind"); k != "" {
		if k != "article" && k != "brief" {
			writeErr(w, http.StatusBadRequest, "bad_kind", "kind is article or brief.")
			return
		}
		where = append(where, "n.kind = "+arg(k))
	}
	if sec := q.Get("section"); sec != "" {
		if !newsSections[sec] {
			writeErr(w, http.StatusBadRequest, "bad_section", "No such section.")
			return
		}
		where = append(where, "n.section = "+arg(sec))
	}
	if b := q.Get("before"); b != "" {
		t, err := time.Parse(time.RFC3339Nano, b)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "bad_before", "before is a time (RFC 3339).")
			return
		}
		where = append(where, "n.published_at < "+arg(t))
	}
	limit := 30
	if l, err := strconv.Atoi(q.Get("limit")); err == nil && l > 0 {
		limit = min(l, 100)
	}
	items, err := s.queryNews(r, `WHERE `+strings.Join(where, " AND ")+` ORDER BY n.published_at DESC, n.id DESC LIMIT `+arg(limit), args...)
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// getNews: GET /api/news/{slug}, one published piece with its body. Its number works too, for
// short links (/n/33).
func (s *Server) getNews(w http.ResponseWriter, r *http.Request) {
	n, err := scanNews(s.db.QueryRow(r.Context(), `SELECT `+newsCols+`, n.body`+newsFrom+` WHERE (n.slug = $1 OR n.id::text = $1) AND `+newsPublished+` ORDER BY n.slug = $1 DESC LIMIT 1`, r.PathValue("slug")), true)
	if isNotFound(err) {
		writeErr(w, http.StatusNotFound, "not_found", "No such story.")
		return
	} else if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, n)
}

// ── The team's desk (/admin/news) ───────────────────────────────

// adminListNews: GET /api/admin/news, every piece, drafts and scheduled ones included.
func (s *Server) adminListNews(w http.ResponseWriter, r *http.Request) {
	items, err := s.queryNews(r, `ORDER BY n.status = 'published', coalesce(n.published_at, n.updated_at) DESC, n.id DESC`)
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) adminGetNews(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusNotFound, "not_found", "No such story.")
		return
	}
	n, err := scanNews(s.db.QueryRow(r.Context(), `SELECT `+newsCols+`, n.body`+newsFrom+` WHERE n.id = $1`, id), true)
	if isNotFound(err) {
		writeErr(w, http.StatusNotFound, "not_found", "No such story.")
		return
	} else if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, n)
}

type newsInput struct {
	Kind         string     `json:"kind"`
	Slug         string     `json:"slug"`
	Title        string     `json:"title"`
	Dek          string     `json:"dek"`
	Body         string     `json:"body"`
	Section      string     `json:"section"`
	SourceName   string     `json:"sourceName"`
	SourceURL    string     `json:"sourceUrl"`
	ImageURL     string     `json:"imageUrl"`
	ImageCaption string     `json:"imageCaption"`
	Related      []string   `json:"related"`
	Featured     bool       `json:"featured"`
	Status       string     `json:"status"`
	PublishedAt  *time.Time `json:"publishedAt"`
	// Lead: the posted link this story covers, when an editor writes it from one.
	Lead *int64 `json:"lead"`
}

var slugJunk = regexp.MustCompile(`[^a-z0-9]+`)

// newsRelated: a catalogue page a story can show as a card.
var newsRelated = regexp.MustCompile(`^/(models/[a-z0-9._-]+/[a-z0-9._-]+|(vendors|services|apps|hardware|datasets|papers|model-families|benchmarks)/[a-z0-9._-]+)$`)

// newsSlug: "Suno's v6, heard blind" → "sunos-v6-heard-blind".
func newsSlug(title string) string {
	var b strings.Builder
	for _, r := range norm.NFKD.String(strings.ToLower(title)) {
		if !unicode.Is(unicode.Mn, r) && r != '\'' && r != '’' {
			b.WriteRune(r)
		}
	}
	s := strings.Trim(slugJunk.ReplaceAllString(b.String(), "-"), "-")
	if len(s) > 80 {
		s = strings.TrimRight(s[:80], "-")
		if i := strings.LastIndex(s, "-"); i > 40 {
			s = s[:i]
		}
	}
	return s
}

// check tidies the input and says what is wrong with it, if anything.
func (in *newsInput) check() string {
	in.Title = strings.Join(strings.Fields(in.Title), " ")
	in.Dek = strings.TrimSpace(in.Dek)
	in.Body = strings.TrimSpace(strings.ReplaceAll(in.Body, "\r\n", "\n"))
	in.SourceName, in.SourceURL = strings.TrimSpace(in.SourceName), strings.TrimSpace(in.SourceURL)
	in.ImageURL, in.ImageCaption = strings.TrimSpace(in.ImageURL), strings.TrimSpace(in.ImageCaption)
	in.Slug = strings.TrimSpace(in.Slug)
	if in.Slug == "" {
		in.Slug = newsSlug(in.Title)
	} else {
		in.Slug = newsSlug(in.Slug)
	}
	switch {
	case in.Kind != "article" && in.Kind != "brief":
		return "Choose an article or a brief."
	case utf8.RuneCountInString(in.Title) < 4 || utf8.RuneCountInString(in.Title) > 160:
		return "The headline is 4 to 160 characters."
	case in.Slug == "":
		return "The address needs letters or digits."
	case in.Slug == "links":
		return "That address is taken by the links page: choose another."
	case !newsSections[in.Section]:
		return "Choose a section."
	case newsVisible(in.Dek) > 600 || utf8.RuneCountInString(in.Dek) > 2000:
		return "Keep the standfirst to 600 characters."
	case in.Kind == "brief" && in.Dek == "":
		return "A brief needs its text."
	case in.Kind == "brief" && newsVisible(in.Dek)+newsVisible(in.Body) > newsBriefMax:
		return "A brief is short: keep its text and the line under it to 1,000 characters together (link addresses don't count), or make it an article."
	case utf8.RuneCountInString(in.Body) > 80000:
		return "The body is too long (80,000 characters at most)."
	case in.SourceURL != "" && !strings.HasPrefix(in.SourceURL, "https://") && !strings.HasPrefix(in.SourceURL, "http://"):
		return "The source link starts with https://."
	case utf8.RuneCountInString(in.SourceName) > 80:
		return "Keep the source's name short."
	case in.ImageURL != "" && !strings.HasPrefix(in.ImageURL, "https://") && !strings.HasPrefix(in.ImageURL, "/"):
		return "The image is a link (https://…) or a path on this site (/…)."
	case utf8.RuneCountInString(in.ImageCaption) > 300:
		return "Keep the caption to 300 characters."
	case in.Status != "draft" && in.Status != "published":
		return "The status is draft or published."
	case len(in.Related) > 8:
		return "Link at most eight catalogue items."
	}
	seen := map[string]bool{}
	related := []string{}
	for _, p := range in.Related {
		p = strings.TrimRight(strings.TrimSpace(p), "/")
		if id, ok := strings.CutPrefix(p, "/providers/"); ok { // the name of /services until v0.171
			p = "/services/" + id
		}
		if !newsRelated.MatchString(p) {
			return "Catalogue items are pages of this site: /models/…, /vendors/…, /services/…, /apps/…, /hardware/…, /datasets/…, /papers/…, /model-families/… or /benchmarks/…."
		}
		if !datasetsPublic && strings.HasPrefix(p, "/datasets/") {
			return "Datasets are not public yet, so a story cannot link to one."
		}
		if !papersPublic && strings.HasPrefix(p, "/papers/") {
			return "Papers are not public yet, so a story cannot link to one."
		}
		if !seen[p] {
			seen[p] = true
			related = append(related, p)
		}
	}
	in.Related = related
	if in.Status == "published" && in.PublishedAt == nil {
		now := time.Now()
		in.PublishedAt = &now
	}
	if in.Kind == "brief" {
		in.Featured = false
	}
	return ""
}

func (s *Server) adminSaveNews(w http.ResponseWriter, r *http.Request) {
	var in newsInput
	if err := readJSON(r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "That request could not be read.")
		return
	}
	if msg := in.check(); msg != "" {
		writeErr(w, http.StatusBadRequest, "bad_news", msg)
		return
	}
	// A published story covers only what the catalogue has: what's missing is added first.
	if in.Status == "published" {
		missing, err := s.missingRelated(r.Context(), in.Related)
		if err != nil {
			s.internal(w, err)
			return
		}
		if len(missing) > 0 {
			writeErr(w, http.StatusBadRequest, "not_in_catalogue", "Add these to the catalogue before publishing: "+strings.Join(missing, ", ")+".")
			return
		}
	}
	var id int64
	var err error
	if p := r.PathValue("id"); p != "" {
		if id, err = strconv.ParseInt(p, 10, 64); err != nil {
			writeErr(w, http.StatusNotFound, "not_found", "No such story.")
			return
		}
		tag, e := s.db.Exec(r.Context(), `UPDATE news SET kind = $2, slug = $3, title = $4, dek = $5, body = $6, section = $7,
			source_name = $8, source_url = $9, image_url = $10, image_caption = $11, featured = $12, status = $13,
			published_at = $14, related = $15, updated_at = now() WHERE id = $1`,
			id, in.Kind, in.Slug, in.Title, in.Dek, in.Body, in.Section, in.SourceName, in.SourceURL, in.ImageURL, in.ImageCaption, in.Featured, in.Status, in.PublishedAt, in.Related)
		if e == nil && tag.RowsAffected() == 0 {
			writeErr(w, http.StatusNotFound, "not_found", "No such story.")
			return
		}
		err = e
	} else {
		err = s.db.QueryRow(r.Context(), `INSERT INTO news (kind, slug, title, dek, body, section, source_name, source_url, image_url, image_caption,
			featured, status, published_at, author_id, related) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15) RETURNING id`,
			in.Kind, in.Slug, in.Title, in.Dek, in.Body, in.Section, in.SourceName, in.SourceURL, in.ImageURL, in.ImageCaption, in.Featured, in.Status, in.PublishedAt, userFrom(r).ID, in.Related).Scan(&id)
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		writeErr(w, http.StatusConflict, "slug_taken", "Another story has that address: change it.")
		return
	} else if err != nil {
		s.internal(w, err)
		return
	}
	if in.Lead != nil {
		if err := s.leadStory(r.Context(), id, *in.Lead); err != nil {
			s.internal(w, err)
			return
		}
	}
	if err := s.creditLeads(r.Context(), id); err != nil {
		s.internal(w, err)
		return
	}
	r.SetPathValue("id", strconv.FormatInt(id, 10))
	s.adminGetNews(w, r)
}

func (s *Server) adminDeleteNews(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	tag, err := s.db.Exec(r.Context(), `DELETE FROM news WHERE id = $1`, id)
	if err != nil {
		s.internal(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		writeErr(w, http.StatusNotFound, "not_found", "No such story.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// missingRelated: the catalogue pages a story names that the catalogue doesn't have.
// Models, makers, services, apps and devices are checked; family and benchmark pages are left
// to the editor.
func (s *Server) missingRelated(ctx context.Context, related []string) ([]string, error) {
	var missing []string
	for _, p := range related {
		parts := strings.SplitN(strings.TrimPrefix(p, "/"), "/", 2)
		if len(parts) < 2 {
			continue
		}
		var q string
		switch parts[0] {
		case "models":
			q = `SELECT EXISTS (SELECT 1 FROM models WHERE id = $1)`
		case "vendors":
			q = `SELECT EXISTS (SELECT 1 FROM vendors WHERE id = $1)`
		case "datasets":
			q = `SELECT EXISTS (SELECT 1 FROM datasets WHERE id = $1)`
		case "papers":
			q = `SELECT EXISTS (SELECT 1 FROM papers WHERE id = $1)`
		case "services", "apps", "hardware":
			q = `SELECT EXISTS (SELECT 1 FROM services WHERE id = $1)`
		default:
			continue
		}
		var ok bool
		if err := s.db.QueryRow(ctx, q, parts[1]).Scan(&ok); err != nil {
			return nil, err
		}
		if !ok {
			missing = append(missing, p)
		}
	}
	return missing, nil
}
