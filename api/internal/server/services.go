package server

import (
	"context"
	"encoding/json"
	"net/http"
)

// Services: where people can use music AI models (a maker's own service, a
// hosting platform, an aggregator, an app, a local runtime or a hardware device), and which catalog
// models each offers. Edited in the catalog (catalog_edit.go) since v0.154.

type service struct {
	ID   string          `json:"id"`
	Name string          `json:"name"`
	Meta json.RawMessage `json:"meta"`
	// Its logo file in /logos: its own, else (for a maker's own service) its vendor's.
	Logo   *string `json:"logo"`
	Offers []offer `json:"offers"`
	// The device's apps or the app's devices (one service only): the same product in another form.
	Related []relatedService `json:"related,omitempty"`
}

type relatedService struct {
	ID    string          `json:"id"`
	Name  string          `json:"name"`
	Kinds json.RawMessage `json:"kinds"`
	Logo  *string         `json:"logo"`
}

// offer is one catalog model on one service, with the model's own facts for
// listing and filtering.
type offer struct {
	Service      string          `json:"service"`
	Model        string          `json:"model"`
	ModelName    string          `json:"modelName"`
	Vendor       string          `json:"vendor"`
	VendorName   string          `json:"vendorName"`
	Weights      string          `json:"weights"`
	Series       *string         `json:"series"`
	Capabilities []string        `json:"capabilities"`
	Logo         *string         `json:"logo"`
	Meta         json.RawMessage `json:"meta"`
	// Music Intelligence's systems that generate this model through this service: the offer is tested.
	TestedBy []string `json:"testedBy"`
}

// testedBy: the systems that generate an offer's model through its service.
const testedBy = `COALESCE(ARRAY(SELECT y.id FROM systems y WHERE y.model_id = o.model_id AND y.meta->>'service' = o.service_id ORDER BY y.id), '{}')`

const offerSelect = `SELECT o.service_id, m.id, m.name, v.id, v.name, m.weights, m.meta->>'series',
		COALESCE(ARRAY(SELECT jsonb_array_elements_text(m.meta->'capabilities')), '{}'),
		coalesce(m.meta->>'logo', v.meta->>'logo'), o.meta, ` + testedBy + `
	FROM service_offers o JOIN models m ON m.id = o.model_id JOIN vendors v ON v.id = m.vendor_id`

func (s *Server) offers(ctx context.Context, where string, arg any) ([]offer, error) {
	rows, err := s.db.Query(ctx, offerSelect+` WHERE `+where+` ORDER BY o.service_id, o.sort`, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []offer{}
	for rows.Next() {
		var o offer
		if err := rows.Scan(&o.Service, &o.Model, &o.ModelName, &o.Vendor, &o.VendorName, &o.Weights, &o.Series, &o.Capabilities, &o.Logo, &o.Meta, &o.TestedBy); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (s *Server) loadServices(ctx context.Context, where string, arg any) ([]*service, error) {
	q := `SELECT s.id, s.name, s.meta, coalesce(s.meta->>'logo', v.meta->>'logo')
		FROM services s LEFT JOIN vendors v ON v.id = s.meta->>'vendor'`
	args := []any{}
	if where != "" {
		q += ` WHERE ` + where
		args = append(args, arg)
	}
	rows, err := s.db.Query(ctx, q+` ORDER BY lower(s.name)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*service{}
	for rows.Next() {
		sv := &service{Offers: []offer{}}
		if err := rows.Scan(&sv.ID, &sv.Name, &sv.Meta, &sv.Logo); err != nil {
			return nil, err
		}
		out = append(out, sv)
	}
	return out, rows.Err()
}

// GET /api/services: every service with its offers.
func (s *Server) listServices(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	svs, err := s.loadServices(ctx, "", nil)
	if err != nil {
		s.internal(w, err)
		return
	}
	all, err := s.offers(ctx, `$1::bool`, true)
	if err != nil {
		s.internal(w, err)
		return
	}
	by := map[string]*service{}
	for _, sv := range svs {
		by[sv.ID] = sv
	}
	for _, o := range all {
		if sv := by[o.Service]; sv != nil {
			sv.Offers = append(sv.Offers, o)
		}
	}
	writeJSON(w, http.StatusOK, svs)
}

// GET /api/services/{id}
func (s *Server) getService(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	svs, err := s.loadServices(ctx, `s.id = $1`, r.PathValue("id"))
	if err != nil {
		s.internal(w, err)
		return
	}
	if len(svs) == 0 {
		writeErr(w, http.StatusNotFound, "not_found", "No such service.")
		return
	}
	sv := svs[0]
	if sv.Offers, err = s.offers(ctx, `o.service_id = $1`, sv.ID); err != nil {
		s.internal(w, err)
		return
	}
	if sv.Related, err = s.relatedServices(ctx, sv.ID); err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sv)
}

// relatedServices: named by this service, or naming it.
func (s *Server) relatedServices(ctx context.Context, id string) ([]relatedService, error) {
	rows, err := s.db.Query(ctx, `SELECT s.id, s.name, coalesce(s.meta->'kinds', '[]'), coalesce(s.meta->>'logo', v.meta->>'logo')
		FROM services s LEFT JOIN vendors v ON v.id = s.meta->>'vendor'
		WHERE s.meta->'related' ? $1 OR (SELECT me.meta->'related' ? s.id FROM services me WHERE me.id = $1)
		ORDER BY lower(s.name)`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []relatedService
	for rows.Next() {
		var x relatedService
		if err := rows.Scan(&x.ID, &x.Name, &x.Kinds, &x.Logo); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// modelServices: the services offering one model, for its page.
type modelService struct {
	ID    string          `json:"id"`
	Name  string          `json:"name"`
	Kinds json.RawMessage `json:"kinds"`
	Logo  *string         `json:"logo"`
	Offer json.RawMessage `json:"offer"`
	// The service's own access, when the offer names none.
	Access   json.RawMessage `json:"access"`
	TestedBy []string        `json:"testedBy"`
	// Free software: no price to record.
	Free bool `json:"free"`
}

func (s *Server) modelServices(ctx context.Context, id string) ([]modelService, error) {
	rows, err := s.db.Query(ctx, `SELECT s.id, s.name, coalesce(s.meta->'kinds', '[]'), coalesce(s.meta->>'logo', v.meta->>'logo'),
			o.meta, coalesce(s.meta->'access', '[]'), `+testedBy+`, coalesce(s.meta->'pricing'->>'model' = 'free', false)
		FROM service_offers o JOIN services s ON s.id = o.service_id LEFT JOIN vendors v ON v.id = s.meta->>'vendor'
		WHERE o.model_id = $1
		ORDER BY (s.meta->'kinds' ? 'official') DESC, coalesce(o.meta->>'status' = 'removed', false), lower(s.name)`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []modelService{}
	for rows.Next() {
		var x modelService
		if err := rows.Scan(&x.ID, &x.Name, &x.Kinds, &x.Logo, &x.Offer, &x.Access, &x.TestedBy, &x.Free); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}
