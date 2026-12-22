package server

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/jackc/pgx/v5"
)

// Datasets: what models are trained and tested on. Edited in the catalog (catalog_edit.go);
// a model names the ones it was trained on in its own document, under training.

// datasetsPublic: while false, only admins see datasets and what models were trained on:
// other answers leave both out, the open data and the histories included. Turn it on
// together with DATASETS_PUBLIC in web/src/lib/datasets.ts.
const datasetsPublic = false

type adminViewKey struct{}

// seesDatasets: whether this answer may hold datasets and training data.
func seesDatasets(r *http.Request) bool {
	return datasetsPublic || r.Context().Value(adminViewKey{}) != nil
}

// forAdmins marks an admin's request, so that h's answer can hold what is not public yet
// (seesDatasets, seesPapers). public answers everyone else: h itself, or h behind shared, whose kept
// answers are then never an admin's.
func (s *Server) forAdmins(h, public http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !datasetsPublic || !papersPublic {
			if u, err := s.currentUser(r); err == nil && u != nil && u.Admin {
				h(w, r.WithContext(context.WithValue(r.Context(), adminViewKey{}, true)))
				return
			}
		}
		public(w, r)
	}
}

// onlyDatasets: h, or "not found" for those who cannot see datasets.
func onlyDatasets(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !seesDatasets(r) {
			writeErr(w, http.StatusNotFound, "not_found", "No such page.")
			return
		}
		h(w, r)
	}
}

// publicRevision: in SQL, whether a catalog revision r shows to someone who sees datasets ($n)
// and papers ($m) or not: neither of them, and no edit of a hidden field alone (hiddenField).
func publicRevision(datasets, papers string) string {
	return `(` + datasets + `::bool OR (r.kind <> 'dataset'
		AND NOT (r.kind = 'model' AND r.action = 'update' AND r.before - 'training' = r.after - 'training')
		AND NOT (r.kind = 'paper' AND r.action = 'update' AND r.before - 'datasets' = r.after - 'datasets')))
		AND (` + papers + `::bool OR r.kind <> 'paper')`
}

// hiddenField: the field of an entry that names datasets, left out for those who don't see
// them: what a model was trained on, and the datasets a paper is about.
var hiddenField = map[string]string{"model": "training", "paper": "datasets"}

// withoutHidden: an entry's document without its hidden field.
func withoutHidden(kind string, doc []byte) []byte {
	field := hiddenField[kind]
	var d map[string]json.RawMessage
	if field == "" || json.Unmarshal(doc, &d) != nil || d[field] == nil {
		return doc
	}
	delete(d, field)
	out, err := json.Marshal(d)
	if err != nil {
		return nil
	}
	return out
}

type dataset struct {
	ID   string          `json:"id"`
	Name string          `json:"name"`
	Meta json.RawMessage `json:"meta"`
	// Its publisher's logo and name, when the publisher is one of the catalog's makers.
	Logo       *string `json:"logo"`
	VendorName *string `json:"vendorName"`
	// How many catalog models name it as training data.
	Models int `json:"models"`
}

const trainedOn = `m.doc->'training'->'datasets' @> jsonb_build_array(jsonb_build_object('dataset', d.id))`

const datasetSelect = `SELECT d.id, d.name, d.meta, v.meta->>'logo', v.name, (SELECT count(*) FROM models m WHERE ` + trainedOn + `)
	FROM datasets d LEFT JOIN vendors v ON v.id = d.meta->>'vendor'`

func scanDataset(row pgx.CollectableRow) (dataset, error) {
	var d dataset
	return d, row.Scan(&d.ID, &d.Name, &d.Meta, &d.Logo, &d.VendorName, &d.Models)
}

// GET /api/datasets
func (s *Server) listDatasets(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(r.Context(), datasetSelect+` ORDER BY lower(d.name)`)
	if err != nil {
		s.internal(w, err)
		return
	}
	list, err := pgx.CollectRows(rows, scanDataset)
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// trainedModel is a model that names a dataset, with who says so.
type trainedModel struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	VendorName string  `json:"vendorName"`
	Weights    string  `json:"weights"`
	Logo       *string `json:"logo"`
	Basis      string  `json:"basis"`
	Source     string  `json:"source"`
	Note       *string `json:"note"`
}

// GET /api/datasets/{id}: the dataset and the models trained on it.
func (s *Server) getDataset(w http.ResponseWriter, r *http.Request) {
	ctx, id := r.Context(), r.PathValue("id")
	rows, err := s.db.Query(ctx, datasetSelect+` WHERE d.id = $1`, id)
	if err != nil {
		s.internal(w, err)
		return
	}
	d, err := pgx.CollectExactlyOneRow(rows, scanDataset)
	if isNotFound(err) {
		writeErr(w, http.StatusNotFound, "not_found", "No such dataset.")
		return
	} else if err != nil {
		s.internal(w, err)
		return
	}
	rows, err = s.db.Query(ctx, `SELECT m.id, m.name, v.name, m.weights, coalesce(m.meta->>'logo', v.meta->>'logo'), t->>'basis', t->>'source', t->>'note'
		FROM models m JOIN vendors v ON v.id = m.vendor_id
		CROSS JOIN LATERAL jsonb_array_elements(coalesce(m.doc->'training'->'datasets', '[]')) t
		WHERE t->>'dataset' = $1
		ORDER BY array_position(ARRAY['maker','reported','alleged'], t->>'basis'), lower(m.name)`, id)
	if err != nil {
		s.internal(w, err)
		return
	}
	models, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (trainedModel, error) {
		var m trainedModel
		return m, row.Scan(&m.ID, &m.Name, &m.VendorName, &m.Weights, &m.Logo, &m.Basis, &m.Source, &m.Note)
	})
	if err != nil {
		s.internal(w, err)
		return
	}
	papers, err := s.papersAbout(r, "datasets", id)
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"dataset": d, "models": models, "papers": papers})
}

// trainingNames: the names of the datasets a model names, by id, for its page.
func (s *Server) trainingNames(r *http.Request, model string) (map[string]string, error) {
	rows, err := s.db.Query(r.Context(), `SELECT d.id, d.name FROM datasets d JOIN models m ON m.id = $1 AND `+trainedOn, model)
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	var id, name string
	_, err = pgx.ForEachRow(rows, []any{&id, &name}, func() error { names[id] = name; return nil })
	return names, err
}
