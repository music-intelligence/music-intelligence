package server

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// Vendors and models. A system (what battles rate) is a variant of a model; the
// site shows one page per model with all its variants, and one per vendor.

type vendor struct {
	ID     string          `json:"id"`
	Name   string          `json:"name"`
	Meta   json.RawMessage `json:"meta"`
	Models int             `json:"models"`
}

type model struct {
	ID       string          `json:"id"`
	Vendor   string          `json:"vendor"`
	Name     string          `json:"name"`
	Weights  string          `json:"weights"`
	Meta     json.RawMessage `json:"meta"`
	Variants []system        `json:"variants"`
}

const modelSelect = `SELECT id, vendor_id, name, weights, meta FROM models`

func scanModel(row interface{ Scan(...any) error }) (model, error) {
	var m model
	err := row.Scan(&m.ID, &m.Vendor, &m.Name, &m.Weights, &m.Meta)
	m.Variants = []system{}
	return m, err
}

// variantsOf fills each model's variants, in a stable order.
func (s *Server) variantsOf(ctx context.Context, models []*model) error {
	if len(models) == 0 {
		return nil
	}
	ids := make([]string, len(models))
	byID := map[string]*model{}
	for i, m := range models {
		ids[i] = m.ID
		byID[m.ID] = m
	}
	rows, err := s.db.Query(ctx, systemSelect+` WHERE s.model_id = ANY($1) ORDER BY s.variant NULLS FIRST, s.id`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		x, err := scanSystem(rows)
		if err != nil {
			return err
		}
		if m := byID[*x.Model]; m != nil {
			m.Variants = append(m.Variants, x)
		}
	}
	return rows.Err()
}

type placement struct {
	System     string          `json:"system"`
	Experiment string          `json:"experiment"`
	Task       string          `json:"task"`
	FamilySlug string          `json:"familySlug"`
	Row        json.RawMessage `json:"row"`
}

type familyPlacement struct {
	System string          `json:"system"`
	Code   string          `json:"code"`
	Slug   string          `json:"slug"`
	Title  string          `json:"title"`
	Row    json.RawMessage `json:"row"`
}

// placements: where these systems stand on the latest leaderboard of every
// experiment, and on the latest family boards.
func (s *Server) placements(ctx context.Context, systems []string) ([]placement, []familyPlacement, error) {
	ps, fps := []placement{}, []familyPlacement{}
	rows, err := s.db.Query(ctx, `SELECT elem->>'system', l.experiment_id, t.title, f.slug, elem FROM (
			SELECT DISTINCT ON (experiment_id) * FROM leaderboards
			WHERE experiment_id IS NOT NULL AND judges = 'human' ORDER BY experiment_id, computed_at DESC) l
		JOIN experiments e ON e.id = l.experiment_id JOIN tasks t ON t.id = e.task_id
		JOIN families f ON f.code = t.family_code, jsonb_array_elements(l.rows) elem
		WHERE elem->>'system' = ANY($1) ORDER BY l.experiment_id`, systems)
	if err != nil {
		return nil, nil, err
	}
	for rows.Next() {
		var p placement
		if err := rows.Scan(&p.System, &p.Experiment, &p.Task, &p.FamilySlug, &p.Row); err != nil {
			rows.Close()
			return nil, nil, err
		}
		ps = append(ps, p)
	}
	rows.Close()
	frows, err := s.db.Query(ctx, `SELECT elem->>'system', f.code, f.slug, f.title, elem FROM (
			SELECT DISTINCT ON (family_code) * FROM leaderboards
			WHERE family_code IS NOT NULL AND judges = 'human' ORDER BY family_code, computed_at DESC) l
		JOIN families f ON f.code = l.family_code, jsonb_array_elements(l.rows) elem
		WHERE elem->>'system' = ANY($1) ORDER BY f.sort`, systems)
	if err != nil {
		return nil, nil, err
	}
	defer frows.Close()
	for frows.Next() {
		var p familyPlacement
		if err := frows.Scan(&p.System, &p.Code, &p.Slug, &p.Title, &p.Row); err != nil {
			return nil, nil, err
		}
		fps = append(fps, p)
	}
	return ps, fps, frows.Err()
}

func (s *Server) listVendors(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(r.Context(), `SELECT v.id, v.name, v.meta, count(m.id)
		FROM vendors v LEFT JOIN models m ON m.vendor_id = v.id GROUP BY v.id ORDER BY lower(v.name)`)
	if err != nil {
		s.internal(w, err)
		return
	}
	defer rows.Close()
	out := []vendor{}
	for rows.Next() {
		var v vendor
		if err := rows.Scan(&v.ID, &v.Name, &v.Meta, &v.Models); err != nil {
			s.internal(w, err)
			return
		}
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) getVendor(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var v vendor
	err := s.db.QueryRow(ctx, `SELECT id, name, meta FROM vendors WHERE id = $1`, r.PathValue("id")).Scan(&v.ID, &v.Name, &v.Meta)
	if isNotFound(err) {
		writeErr(w, http.StatusNotFound, "not_found", "No such vendor.")
		return
	} else if err != nil {
		s.internal(w, err)
		return
	}
	rows, err := s.db.Query(ctx, modelSelect+` WHERE vendor_id = $1 ORDER BY name`, v.ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	models := []*model{}
	for rows.Next() {
		m, err := scanModel(rows)
		if err != nil {
			rows.Close()
			s.internal(w, err)
			return
		}
		m.Meta = withoutHidden("model", m.Meta) // shown on the model's own page
		models = append(models, &m)
	}
	rows.Close()
	if err := s.variantsOf(ctx, models); err != nil {
		s.internal(w, err)
		return
	}
	ids := []string{}
	for _, m := range models {
		for _, x := range m.Variants {
			ids = append(ids, x.ID)
		}
	}
	_, fps, err := s.placements(ctx, ids)
	if err != nil {
		s.internal(w, err)
		return
	}
	papers, err := s.papersAbout(r, "vendors", v.ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	v.Models = len(models)
	writeJSON(w, http.StatusOK, map[string]any{"vendor": v, "models": models, "families": fps, "papers": papers})
}

func (s *Server) getModel(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	m, err := scanModel(s.db.QueryRow(ctx, modelSelect+` WHERE id = $1`, r.PathValue("vendor")+"/"+r.PathValue("name")))
	if isNotFound(err) {
		writeErr(w, http.StatusNotFound, "not_found", "No such model.")
		return
	} else if err != nil {
		s.internal(w, err)
		return
	}
	if err := s.variantsOf(ctx, []*model{&m}); err != nil {
		s.internal(w, err)
		return
	}
	var v vendor
	if err := s.db.QueryRow(ctx, `SELECT id, name, meta FROM vendors WHERE id = $1`, m.Vendor).Scan(&v.ID, &v.Name, &v.Meta); err != nil {
		s.internal(w, err)
		return
	}
	ids := make([]string, len(m.Variants))
	for i, x := range m.Variants {
		ids[i] = x.ID
	}
	ps, fps, err := s.placements(ctx, ids)
	if err != nil {
		s.internal(w, err)
		return
	}
	prof, err := s.profile(ctx, r, m)
	if err != nil {
		s.internal(w, err)
		return
	}
	svs, err := s.modelServices(ctx, m.ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	// Datasets by id, for those who see them; every other answer leaves the training data out.
	trained := map[string]string{}
	if seesDatasets(r) {
		if trained, err = s.trainingNames(r, m.ID); err != nil {
			s.internal(w, err)
			return
		}
	} else {
		m.Meta = withoutHidden("model", m.Meta)
	}
	papers, err := s.papersAbout(r, "models", m.ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"model": m, "vendor": v, "placements": ps, "families": fps, "profile": prof, "services": svs, "datasets": trained, "papers": papers})
}

// ── the catalog ───────────────────────────────────────────────

// catalogEntry is one model, app, plugin or library, with what it does (the
// benchmark families it covers) and where Music Intelligence has benchmarked it.
type catalogEntry struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	Vendor       string          `json:"vendor"`
	VendorName   string          `json:"vendorName"`
	Weights      string          `json:"weights"`
	Kind         string          `json:"kind"`
	Status       string          `json:"status"`
	Capabilities []string        `json:"capabilities"`
	Meta         json.RawMessage `json:"meta"`
	// Families with a benchmark experiment that includes one of its variants.
	Benchmarked []string `json:"benchmarked"`
	// Its logo file in /logos: the model's own, else its vendor's.
	Logo *string `json:"logo"`
	// By family code: where its best-rated variant stands on that family's
	// latest leaderboard.
	Ratings map[string]catalogRating `json:"ratings"`
}

type catalogRating struct {
	Rating float64 `json:"rating"`
	Rank   *int    `json:"rank"`
	System string  `json:"system"`
}

// catalog: GET /api/catalog, every entry and the families to choose by.
func (s *Server) catalog(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	rows, err := s.db.Query(ctx, `SELECT m.id, m.name, m.vendor_id, v.name, m.weights,
			coalesce(m.meta->>'kind', 'model'),
			coalesce(m.meta->>'status', CASE WHEN m.weights = 'announced' THEN 'announced' ELSE 'available' END),
			coalesce(ARRAY(SELECT jsonb_array_elements_text(m.meta->'capabilities')), '{}'),
			CASE WHEN $1 THEN m.meta ELSE m.meta - 'training' END - 'capabilities' - 'kind' - 'status',
			coalesce(b.families, '{}'),
			coalesce(m.meta->>'logo', v.meta->>'logo')
		FROM models m JOIN vendors v ON v.id = m.vendor_id
		-- The families each model's variants were tested in, gathered once for all models.
		LEFT JOIN (SELECT s.model_id, array_agg(DISTINCT t.family_code ORDER BY t.family_code) AS families
			FROM systems s JOIN experiments e ON s.id = ANY(e.systems) JOIN tasks t ON t.id = e.task_id
			WHERE s.model_id IS NOT NULL GROUP BY 1) b ON b.model_id = m.id
		-- Upcoming first, soonest expected first; then newest released.
		ORDER BY coalesce(m.meta->>'status', CASE WHEN m.weights = 'announced' THEN 'announced' ELSE 'available' END) <> 'announced',
			m.meta->>'expected' NULLS LAST, m.meta->>'released' DESC NULLS LAST, lower(m.name)`, seesDatasets(r))
	if err != nil {
		s.internal(w, err)
		return
	}
	defer rows.Close()
	entries := []catalogEntry{}
	for rows.Next() {
		var e catalogEntry
		if err := rows.Scan(&e.ID, &e.Name, &e.Vendor, &e.VendorName, &e.Weights, &e.Kind, &e.Status, &e.Capabilities, &e.Meta, &e.Benchmarked, &e.Logo); err != nil {
			s.internal(w, err)
			return
		}
		e.Ratings = map[string]catalogRating{}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		s.internal(w, err)
		return
	}
	rows.Close()
	// Each model's best-rated variant on every family's latest leaderboard.
	rrows, err := s.db.Query(ctx, `SELECT DISTINCT ON (sy.model_id, l.family_code) sy.model_id, l.family_code,
			(elem->>'rating')::float8, (elem->>'rank')::int, sy.id
		FROM (SELECT DISTINCT ON (family_code) * FROM leaderboards
			WHERE family_code IS NOT NULL AND judges = 'human' ORDER BY family_code, computed_at DESC) l,
			jsonb_array_elements(l.rows) elem
		JOIN systems sy ON sy.id = elem->>'system'
		WHERE sy.model_id IS NOT NULL AND elem->>'rating' IS NOT NULL
		ORDER BY sy.model_id, l.family_code, (elem->>'rating')::float8 DESC`)
	if err != nil {
		s.internal(w, err)
		return
	}
	defer rrows.Close()
	byID := map[string]*catalogEntry{}
	for i := range entries {
		byID[entries[i].ID] = &entries[i]
	}
	for rrows.Next() {
		var model, code string
		var cr catalogRating
		if err := rrows.Scan(&model, &code, &cr.Rating, &cr.Rank, &cr.System); err != nil {
			s.internal(w, err)
			return
		}
		if e := byID[model]; e != nil {
			e.Ratings[code] = cr
		}
	}
	if err := rrows.Err(); err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": entries})
}

// GET /api/counts: how many entries each directory lists (models, makers, online services,
// apps you run yourself, hardware, datasets, papers), for the sidebar on every page. Small and cheap, unlike the lists.
// A device is a service with the device kind, an app one with a local, hybrid or installed kind, as the web app's serviceDir.
func (s *Server) counts(w http.ResponseWriter, r *http.Request) {
	var c struct {
		Models int `json:"models"`
		// Models with a variant in at least one benchmark experiment, for the homepage.
		Benchmarked int `json:"benchmarked"`
		Makers      int `json:"makers"`
		Services    int `json:"services"`
		Providers   int `json:"providers"` // the older name of services
		Apps        int `json:"apps"`
		Hardware    int `json:"hardware"`
		// Only for those who see datasets.
		Datasets *int `json:"datasets,omitempty"`
		// Only for those who see papers.
		Papers *int `json:"papers,omitempty"`
		// Battles that can be dealt: pairs of songs for the same brief by two
		// different systems, in the active benchmarks people vote in.
		Battles int `json:"battles"`
		// When the newest News story went out (none: null), for the sidebar's "new" mark.
		NewsAt *time.Time `json:"newsAt"`
	}
	err := s.db.QueryRow(r.Context(), `SELECT
		(SELECT count(*) FROM models m JOIN vendors v ON v.id = m.vendor_id),
		(SELECT count(DISTINCT s.model_id) FROM systems s JOIN models m ON m.id = s.model_id
			WHERE EXISTS (SELECT 1 FROM experiments e WHERE s.id = ANY(e.systems))),
		(SELECT count(*) FROM vendors),
		(SELECT count(*) FROM services WHERE NOT coalesce(meta->'kinds' ?| ARRAY['local','hybrid','installed','device'], false)),
		(SELECT count(*) FROM services WHERE coalesce(meta->'kinds' ?| ARRAY['local','hybrid','installed'], false)),
		(SELECT count(*) FROM services WHERE coalesce(meta->'kinds' ? 'device', false)),
		(SELECT count(*) FROM datasets WHERE $1),
		(SELECT count(*) FROM papers WHERE $2),
		-- Pairs of outputs by different systems for one brief: counted per brief from how
		-- many each system has, (n² − Σ nₛ²) / 2, instead of joining every pair.
		(SELECT coalesce(sum(p), 0)::bigint FROM (
			SELECT (sum(n) * sum(n) - sum(n * n)) / 2 AS p FROM (
				SELECT a.experiment_id, a.brief_id, a.system_id, count(*) AS n FROM outputs a
				JOIN experiments e ON e.id = a.experiment_id
				WHERE e.status = 'active' AND `+votable("e")+` AND a.system_id = ANY(e.systems)
				GROUP BY 1, 2, 3) per
			GROUP BY experiment_id, brief_id) pairs),
		(SELECT max(published_at) FROM news WHERE status = 'published' AND published_at <= now())`, seesDatasets(r), seesPapers(r)).
		Scan(&c.Models, &c.Benchmarked, &c.Makers, &c.Services, &c.Apps, &c.Hardware, &c.Datasets, &c.Papers, &c.Battles, &c.NewsAt)
	if err != nil {
		s.internal(w, err)
		return
	}
	if !seesDatasets(r) {
		c.Datasets = nil
	}
	if !seesPapers(r) {
		c.Papers = nil
	}
	c.Providers = c.Services
	writeJSON(w, http.StatusOK, c)
}
