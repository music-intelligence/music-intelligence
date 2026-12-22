package server

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/jackc/pgx/v5"
)

// Papers: research on music and audio AI. Edited in the catalog (catalog_edit.go); a paper
// names the models, datasets and makers it is about, and their pages list it from there.

// papersPublic: while false, only admins see papers, as with datasetsPublic (datasets.go).
// Turn it on together with PAPERS_PUBLIC in web/src/lib/papers.ts.
const papersPublic = false

// seesPapers: whether this answer may hold papers.
func seesPapers(r *http.Request) bool {
	return papersPublic || r.Context().Value(adminViewKey{}) != nil
}

// onlyPapers: h, or "not found" for those who cannot see papers.
func onlyPapers(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !seesPapers(r) {
			writeErr(w, http.StatusNotFound, "not_found", "No such page.")
			return
		}
		h(w, r)
	}
}

type paper struct {
	ID   string          `json:"id"`
	Name string          `json:"name"`
	Meta json.RawMessage `json:"meta"`
	// The logo of the first maker it names, for its row.
	Logo *string `json:"logo"`
}

const paperSelect = `SELECT p.id, p.name, p.meta, (SELECT v.meta->>'logo' FROM vendors v WHERE v.id = p.meta->'vendors'->>0) FROM papers p`

const paperOrder = ` ORDER BY p.meta->>'published' DESC, lower(p.name)`

func (s *Server) papers(r *http.Request, where string, args ...any) ([]paper, error) {
	rows, err := s.db.Query(r.Context(), paperSelect+where+paperOrder, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (paper, error) {
		var p paper
		err := row.Scan(&p.ID, &p.Name, &p.Meta, &p.Logo)
		if !seesDatasets(r) {
			p.Meta = withoutHidden("paper", p.Meta)
		}
		return p, err
	})
}

// papersAbout: the papers that name an entry (field is models, datasets or vendors), for its
// page; none for those who cannot see papers.
func (s *Server) papersAbout(r *http.Request, field, id string) ([]paper, error) {
	if !seesPapers(r) {
		return []paper{}, nil
	}
	return s.papers(r, ` WHERE p.meta->$1::text ? $2::text`, field, id)
}

// GET /api/papers, newest first
func (s *Server) listPapers(w http.ResponseWriter, r *http.Request) {
	list, err := s.papers(r, "")
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// paperSubject is a catalog entry a paper is about.
type paperSubject struct {
	Kind string  `json:"kind"`
	ID   string  `json:"id"`
	Name string  `json:"name"`
	By   *string `json:"by"`
	Logo *string `json:"logo"`
}

type paperStory struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

// GET /api/papers/{id}: the paper, the entries it is about and the News stories on it.
func (s *Server) getPaper(w http.ResponseWriter, r *http.Request) {
	ctx, id := r.Context(), r.PathValue("id")
	list, err := s.papers(r, ` WHERE p.id = $1`, id)
	if err != nil {
		s.internal(w, err)
		return
	}
	if len(list) == 0 {
		writeErr(w, http.StatusNotFound, "not_found", "No such paper.")
		return
	}
	about, err := s.paperSubjects(ctx, id, seesDatasets(r))
	if err != nil {
		s.internal(w, err)
		return
	}
	// A story is on the paper when it links to its page here or has the paper as its source.
	rows, err := s.db.Query(ctx, `SELECT n.slug, n.title FROM news n JOIN papers p ON p.id = $1
		WHERE n.status = 'published' AND n.published_at <= now()
			AND ('/papers/' || p.id = ANY(n.related) OR rtrim(n.source_url, '/') = rtrim(p.meta->>'url', '/'))
		ORDER BY n.published_at DESC`, id)
	if err != nil {
		s.internal(w, err)
		return
	}
	stories, err := pgx.CollectRows(rows, pgx.RowToStructByPos[paperStory])
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"paper": list[0], "about": about, "news": stories})
}

func (s *Server) paperSubjects(ctx context.Context, id string, datasets bool) ([]paperSubject, error) {
	rows, err := s.db.Query(ctx, `
		SELECT x.kind, x.id, x.name, x.by, x.logo FROM papers p CROSS JOIN LATERAL (
			SELECT 1 AS o, 'model' AS kind, m.id, m.name, v.name AS by, coalesce(m.meta->>'logo', v.meta->>'logo') AS logo
				FROM models m JOIN vendors v ON v.id = m.vendor_id WHERE p.meta->'models' ? m.id
			UNION ALL SELECT 2, 'dataset', d.id, d.name, d.meta->>'publisher', v.meta->>'logo'
				FROM datasets d LEFT JOIN vendors v ON v.id = d.meta->>'vendor' WHERE $2 AND p.meta->'datasets' ? d.id
			UNION ALL SELECT 3, 'vendor', v.id, v.name, NULL, v.meta->>'logo' FROM vendors v WHERE p.meta->'vendors' ? v.id
		) x WHERE p.id = $1 ORDER BY x.o, lower(x.name)`, id, datasets)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[paperSubject])
}
