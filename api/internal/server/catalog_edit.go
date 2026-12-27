package server

// The catalog's editing side (v0.154): vendors, models and services, and the capability
// and licence registries, live in the database as documents in the shape their schemas
// in packages/schemas describe. A save validates the document against its schema and
// against the rest of the catalog (the checks `mib validate` ran on the YAML), writes it,
// derives the columns the readers use, and records a public revision.
//
// Editors save from Admin › Catalog (a session) or with `mib catalog` (an API key with
// the 'catalog' scope, made with `mib catalog key`); nothing else can write the catalog.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

type catKind struct{ table, schema string }

var catKinds = map[string]catKind{
	"vendor":  {"vendors", "vendor.json"},
	"model":   {"models", "model.json"},
	"service": {"services", "service.json"},
	"dataset": {"datasets", "dataset.json"},
	"paper":   {"papers", "paper.json"},
}

var registrySchemas = map[string]string{"capabilities": "capabilities.json", "licences": "licences.json"}

// catalogSchemas compiles the JSON schemas the catalog is checked against.
func catalogSchemas(dir string) (map[string]*jsonschema.Schema, error) {
	if dir == "" {
		return nil, errors.New("no schema directory")
	}
	c := jsonschema.NewCompiler()
	out := map[string]*jsonschema.Schema{}
	files := []string{"vendor.json", "model.json", "service.json", "dataset.json", "paper.json", "capabilities.json", "licences.json"}
	for _, f := range files {
		abs, err := filepath.Abs(filepath.Join(dir, f))
		if err != nil {
			return nil, err
		}
		sch, err := c.Compile(abs)
		if err != nil {
			return nil, fmt.Errorf("schema %s: %w", f, err)
		}
		out[f] = sch
	}
	return out, nil
}

// findSchemaDir: the configured folder, or packages/schemas beside the binary's checkout.
func findSchemaDir(configured string) string {
	try := []string{configured}
	if exe, err := os.Executable(); err == nil {
		try = append(try, filepath.Join(filepath.Dir(exe), "..", "packages", "schemas"), filepath.Join(filepath.Dir(exe), "..", "repo", "packages", "schemas"))
	}
	try = append(try, "../packages/schemas", "packages/schemas")
	for _, d := range try {
		if d == "" {
			continue
		}
		if _, err := os.Stat(filepath.Join(d, "model.json")); err == nil {
			return d
		}
	}
	return ""
}

var english = message.NewPrinter(language.English)

// schemaErrors turns a validation error into short lines: where, then what.
func schemaErrors(err error) []string {
	var ve *jsonschema.ValidationError
	if !errors.As(err, &ve) {
		return []string{err.Error()}
	}
	var out []string
	var walk func(e *jsonschema.ValidationError)
	walk = func(e *jsonschema.ValidationError) {
		if len(e.Causes) == 0 {
			loc := "/" + strings.Join(e.InstanceLocation, "/")
			out = append(out, fmt.Sprintf("%s: %s", loc, e.ErrorKind.LocalizedString(english)))
			return
		}
		for _, c := range e.Causes {
			walk(c)
		}
	}
	walk(ve)
	if len(out) > 12 {
		out = append(out[:12], fmt.Sprintf("…and %d more", len(out)-12))
	}
	return out
}

// A version joined to its qualifier with a hyphen: "v6-mini" should be "v6 mini".
var versionHyphen = regexp.MustCompile(`(?i)\bv?\d+(?:\.\d+)*-(?:preview|mini|wild|beta|alpha|flash|turbo|base|large|medium|small|lite|pro|max|plus|instruct|thinking|hd|xl)\b`)

// catalogDoc is a document as JSON; numbers stay json.Number so they round-trip.
type catalogDoc = map[string]any

func dstr(d catalogDoc, k string) string { v, _ := d[k].(string); return v }

func dlist(d catalogDoc, k string) []any { v, _ := d[k].([]any); return v }

func dobj(v any) catalogDoc { m, _ := v.(map[string]any); return m }

func (s *Server) exists(ctx context.Context, q string, args ...any) bool {
	var ok bool
	_ = s.db.QueryRow(ctx, q, args...).Scan(&ok)
	return ok
}

func (s *Server) mediaExists(key string) bool {
	p, ok := s.mediaPath(key)
	if !ok {
		return false
	}
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// registry reads a registry document (capabilities or licences).
func (s *Server) registry(ctx context.Context, id string) (catalogDoc, error) {
	var raw []byte
	err := s.db.QueryRow(ctx, `SELECT doc FROM catalog_registries WHERE id = $1`, id).Scan(&raw)
	if isNotFound(err) {
		return catalogDoc{}, nil
	} else if err != nil {
		return nil, err
	}
	var d catalogDoc
	return d, decodeDoc(raw, &d)
}

func decodeDoc(raw []byte, v any) error {
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.UseNumber()
	return dec.Decode(v)
}

// checkDoc: what is wrong with a document (errors) and what could be better (warnings).
func (s *Server) checkDoc(ctx context.Context, kind, id string, d catalogDoc) (errs, warns []string, err error) {
	bad := func(f string, a ...any) { errs = append(errs, fmt.Sprintf(f, a...)) }
	if dstr(d, "id") != id {
		bad("id is %q, but this is %s %s: an id is permanent", dstr(d, "id"), kind, id)
	}
	if kind == "registry" {
		sch := s.schemas[registrySchemas[id]]
		if sch == nil {
			return []string{"unknown registry " + id}, nil, nil
		}
		if e := sch.Validate(toSchemaValue(without(d, "id"))); e != nil {
			return schemaErrors(e), nil, nil
		}
		errs, err = s.checkRegistry(ctx, id, d)
		return errs, nil, err
	}
	sch := s.schemas[catKinds[kind].schema]
	if sch == nil {
		return nil, nil, errors.New("catalog schemas are not loaded")
	}
	if e := sch.Validate(toSchemaValue(d)); e != nil {
		return schemaErrors(e), nil, nil
	}
	if logo := dstr(d, "logo"); logo != "" && !s.mediaExists("catalog/logos/"+logo) {
		bad("logo %s has not been uploaded", logo)
	}
	switch kind {
	case "model":
		err = s.checkModel(ctx, id, d, bad, &warns)
	case "service":
		err = s.checkService(ctx, id, d, bad)
	case "dataset":
		err = s.checkDataset(ctx, d, bad, &warns)
	case "paper":
		s.checkPaper(ctx, id, d, bad, &warns)
	}
	return errs, warns, err
}

func (s *Server) checkModel(ctx context.Context, id string, d catalogDoc, bad func(string, ...any), warns *[]string) error {
	vendor := dstr(d, "vendor")
	if !s.exists(ctx, `SELECT EXISTS (SELECT 1 FROM vendors WHERE id = $1)`, vendor) {
		bad("unknown vendor %s: add the vendor first", vendor)
	} else if !strings.HasPrefix(id, vendor+"/") {
		bad("the id must start with its vendor, %s/", vendor)
	}
	for _, c := range dlist(d, "capabilities") {
		if !s.exists(ctx, `SELECT EXISTS (SELECT 1 FROM families WHERE code = $1)`, c) {
			bad("unknown benchmark family %v in capabilities", c)
		}
	}
	if m := versionHyphen.FindString(dstr(d, "name")); m != "" {
		bad("the name joins %q with a hyphen; write it with a space (%q)", m, strings.Replace(m, "-", " ", 1))
	}
	if dstr(d, "status") == "announced" {
		if dstr(d, "expected") == "" {
			*warns = append(*warns, "no expected date: the catalog lists announced models soonest first")
		}
	} else if dstr(d, "released") == "" {
		*warns = append(*warns, "no release date: the catalog lists the model last, as Undated (a month or a year is enough; never guess one)")
	}
	// Features and specs: ids the capability registry knows.
	caps := map[string]string{}
	types := map[string]string{}
	rows, err := s.db.Query(ctx, `SELECT id, kind, coalesce(type, '') FROM capabilities`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var cid, ck, ct string
		if err := rows.Scan(&cid, &ck, &ct); err != nil {
			rows.Close()
			return err
		}
		caps[cid], types[cid] = ck, ct
	}
	rows.Close()
	for f := range dobj(d["features"]) {
		if caps[f] != "feature" {
			bad("unknown feature %s: add it to the capability registry first", f)
		}
	}
	for sp, raw := range dobj(d["specs"]) {
		if caps[sp] != "spec" {
			bad("unknown spec %s: add it to the capability registry first", sp)
			continue
		}
		v := raw
		if o := dobj(raw); o != nil {
			v = o["value"]
		}
		if t := types[sp]; t == "number" || t == "duration" {
			if _, ok := v.(json.Number); !ok {
				bad("spec %s is a %s: give a number", sp, t)
			}
		}
	}
	for _, r := range dlist(d, "relations") {
		m := dstr(dobj(r), "model")
		if m == id {
			bad("relation %s points at itself", dstr(dobj(r), "type"))
		} else if !s.exists(ctx, `SELECT EXISTS (SELECT 1 FROM models WHERE id = $1)`, m) {
			bad("relation %s: unknown model %s", dstr(dobj(r), "type"), m)
		}
	}
	// Downloads, and the systems that run them.
	downloads := dlist(d, "downloads")
	if len(downloads) > 0 && dstr(d, "weights") != "open" {
		bad("downloads need open weights")
	}
	ids := map[string]catalogDoc{}
	for _, x := range downloads {
		dl := dobj(x)
		did := dstr(dl, "id")
		if ids[did] != nil {
			bad("two downloads share the id %s", did)
		}
		ids[did] = dl
		if dstr(dl, "by") == "community" && dstr(dl, "publisher") == "" {
			bad("download %s is a community set: name its publisher", did)
		}
		seen := map[string]bool{}
		for _, p := range dlist(dl, "precisions") {
			pid := dstr(dobj(p), "id")
			if seen[pid] {
				bad("download %s lists precision %s twice", did, pid)
			}
			seen[pid] = true
		}
	}
	runs := map[string]bool{}
	srows, err := s.db.Query(ctx, `SELECT id, coalesce(meta->'download'->>'id', ''), coalesce(meta->'download'->>'precision', '') FROM systems WHERE model_id = $1`, id)
	if err != nil {
		return err
	}
	for srows.Next() {
		var sys, did, prec string
		if err := srows.Scan(&sys, &did, &prec); err != nil {
			srows.Close()
			return err
		}
		if did == "" {
			continue
		}
		runs[did] = true
		dl := ids[did]
		if dl == nil {
			bad("system %s runs download %s, which this model no longer lists", sys, did)
			continue
		}
		if !slices.ContainsFunc(dlist(dl, "precisions"), func(p any) bool { return dstr(dobj(p), "id") == prec }) {
			bad("system %s runs download %s at precision %s, which it no longer lists", sys, did, prec)
		}
	}
	srows.Close()
	community := map[string]int{}
	for did, dl := range ids {
		if dstr(dl, "by") == "community" && !runs[did] {
			community[dstr(dl, "format")]++
		}
	}
	for format, n := range community {
		if n > 2 {
			bad("%d community %s downloads Music Intelligence does not run: keep the two most used and link the rest in more_downloads", n, format)
		}
	}
	// Licence terms: a licence the registry has, exceptions only for uses it knows.
	if t := dobj(d["terms"]); t != nil {
		if dstr(d, "weights") == "closed" {
			bad("terms describe a weights licence, but the weights are closed")
		}
		reg, err := s.registry(ctx, "licences")
		if err != nil {
			return err
		}
		known, uses := false, map[string]bool{}
		for _, l := range dlist(reg, "licences") {
			if dstr(dobj(l), "id") == dstr(t, "licence") {
				known = true
			}
		}
		for _, u := range dlist(reg, "uses") {
			uses[dstr(dobj(u), "id")] = true
		}
		if !known {
			bad("unknown licence %s in terms: add it to the licence registry first", dstr(t, "licence"))
		}
		for u := range dobj(t["exceptions"]) {
			if !uses[u] {
				bad("unknown use %s in terms.exceptions", u)
			}
		}
	}
	s.checkTraining(ctx, dobj(d["training"]), bad)
	return nil
}

// checkTraining: what a model was trained on. Its disclosure is about what the maker says,
// so it has to agree with the basis of what is listed.
func (s *Server) checkTraining(ctx context.Context, t catalogDoc, bad func(string, ...any)) {
	if t == nil {
		return
	}
	maker := false
	seen := map[string]bool{}
	for _, x := range dlist(t, "datasets") {
		ds := dstr(dobj(x), "dataset")
		if seen[ds] {
			bad("training lists dataset %s twice", ds)
		}
		seen[ds] = true
		if !s.exists(ctx, `SELECT EXISTS (SELECT 1 FROM datasets WHERE id = $1)`, ds) {
			bad("training names unknown dataset %s: add the dataset first, or describe it under other", ds)
		}
		maker = maker || dstr(dobj(x), "basis") == "maker"
	}
	for _, x := range dlist(t, "other") {
		maker = maker || dstr(dobj(x), "basis") == "maker"
	}
	switch said := dstr(t, "disclosure"); {
	case said == "not-disclosed" && maker:
		bad("training is not-disclosed, but something in it is stated by the maker: use partly or disclosed")
	case said != "not-disclosed" && !maker:
		bad("training is %s, so list what the maker says: a dataset or other with basis maker", said)
	}
}

func (s *Server) checkDataset(ctx context.Context, d catalogDoc, bad func(string, ...any), warns *[]string) error {
	if v := dstr(d, "vendor"); v != "" && !s.exists(ctx, `SELECT EXISTS (SELECT 1 FROM vendors WHERE id = $1)`, v) {
		bad("unknown vendor %s: add the vendor first, or leave it out and name the publisher", v)
	}
	for _, f := range dlist(d, "families") {
		if !s.exists(ctx, `SELECT EXISTS (SELECT 1 FROM families WHERE code = $1)`, f) {
			bad("unknown benchmark family %v in families", f)
		}
	}
	music := dobj(d["music_source"])
	if music == nil {
		*warns = append(*warns, "no music_source: the page says nobody has checked where the music comes from")
	}
	// A leaked or pirated dataset is documented, never handed out.
	if dstr(music, "value") == "pirated" {
		for _, l := range dlist(d, "links") {
			if dstr(dobj(l), "type") == "download" {
				bad("a pirated dataset has no download link: %s", dstr(dobj(l), "url"))
			}
		}
		*warns = append(*warns, "pirated: link only to papers, news or court documents, never to the files or a site that offers them")
	}
	return nil
}

// checkPaper: everything a paper names exists, and no other entry is the same paper.
func (s *Server) checkPaper(ctx context.Context, id string, d catalogDoc, bad func(string, ...any), warns *[]string) {
	named := 0
	for _, k := range []string{"models", "datasets", "vendors"} {
		for _, x := range dlist(d, k) {
			named++
			if !s.exists(ctx, `SELECT EXISTS (SELECT 1 FROM `+k+` WHERE id = $1)`, x) {
				bad("%s names unknown %v: add it first, or leave it out", k, x)
			}
		}
	}
	if named == 0 {
		*warns = append(*warns, "names no model, dataset or maker of the catalog: no other page will lead to it")
	}
	var other string
	if err := s.db.QueryRow(ctx, `SELECT id FROM papers WHERE rtrim(meta->>'url', '/') = rtrim($1, '/') AND id <> $2 LIMIT 1`, dstr(d, "url"), id).Scan(&other); err == nil {
		bad("%s is already this paper", other)
	}
}

func (s *Server) checkService(ctx context.Context, id string, d catalogDoc, bad func(string, ...any)) error {
	if v := dstr(d, "vendor"); v != "" && !s.exists(ctx, `SELECT EXISTS (SELECT 1 FROM vendors WHERE id = $1)`, v) {
		bad("unknown vendor %s", v)
	}
	seen := map[string]bool{}
	for _, o := range dlist(d, "offers") {
		m := dstr(dobj(o), "model")
		if !s.exists(ctx, `SELECT EXISTS (SELECT 1 FROM models WHERE id = $1)`, m) {
			bad("offers unknown model %s: add the model first", m)
		}
		if seen[m] {
			bad("offers %s twice", m)
		}
		seen[m] = true
	}
	// A system that names this service runs one of its offers.
	rows, err := s.db.Query(ctx, `SELECT id, coalesce(model_id, '') FROM systems WHERE meta->>'service' = $1`, id)
	if err != nil {
		return err
	}
	for rows.Next() {
		var sys, m string
		if err := rows.Scan(&sys, &m); err != nil {
			rows.Close()
			return err
		}
		if m != "" && !seen[m] {
			bad("system %s runs %s on this service: keep it among the offers", sys, m)
		}
	}
	rows.Close()
	featured := 0
	for _, x := range dlist(d, "screenshots") {
		sh := dobj(x)
		if f := dstr(sh, "file"); !s.mediaExists("catalog/screenshots/" + id + "/" + f) {
			bad("screenshot %s has not been uploaded", f)
		}
		if b, _ := sh["featured"].(bool); b {
			featured++
		}
	}
	for _, x := range dlist(d, "videos") {
		if f := dstr(dobj(x), "poster"); !s.mediaExists("catalog/screenshots/" + id + "/" + f) {
			bad("video cover %s has not been uploaded", f)
		}
	}
	if featured > 1 {
		bad("only one screenshot can be featured")
	}
	for _, b := range dlist(d, "built_on") {
		if b == id || !s.exists(ctx, `SELECT EXISTS (SELECT 1 FROM services WHERE id = $1)`, b) {
			bad("built_on names unknown service %v", b)
		}
	}
	var where []string
	for _, k := range dlist(d, "kinds") {
		if k == "local" || k == "hybrid" || k == "installed" {
			where = append(where, k.(string))
		}
	}
	if len(where) > 0 && dstr(d, "app_type") == "" {
		bad("installed software (local, hybrid or installed) needs an app_type")
	}
	if len(where) > 1 {
		bad("use one of local, hybrid and installed")
	}
	device := slices.Contains(dlist(d, "kinds"), any("device"))
	if device != (d["device"] != nil) {
		bad("the device kind and the device object go together")
	}
	if device && len(where) > 0 {
		bad("a device is not local, hybrid or installed: device.runs says where its AI runs")
	}
	dv := dobj(d["device"])
	for k := range dobj(dv["evidence"]) {
		// A note alone can need evidence too (own models planned, where it runs in words).
		if dv[k] == nil && dv[k+"_note"] == nil {
			bad("device.evidence names %s, which the device doesn't state", k)
		}
	}
	if d["plugin_formats"] != nil && !slices.Contains(dlist(d, "access"), any("plugin")) {
		bad("plugin_formats needs plugin among its access")
	}
	if d["related"] != nil && !device {
		bad("related goes on the device, and shows on both pages")
	}
	for _, r := range dlist(d, "related") {
		if r == id || !s.exists(ctx, `SELECT EXISTS (SELECT 1 FROM services WHERE id = $1)`, r) {
			bad("related names unknown service %v", r)
		}
	}
	return nil
}

func (s *Server) checkRegistry(ctx context.Context, id string, d catalogDoc) ([]string, error) {
	var errs []string
	bad := func(f string, a ...any) { errs = append(errs, fmt.Sprintf(f, a...)) }
	switch id {
	case "capabilities":
		groups := map[string]bool{}
		for _, g := range dlist(d, "groups") {
			groups[dstr(dobj(g), "id")] = true
		}
		ids := map[string]string{}
		for _, kind := range []string{"features", "specs"} {
			for _, x := range dlist(d, kind) {
				c := dobj(x)
				cid := dstr(c, "id")
				if ids[cid] != "" {
					bad("duplicate id %s", cid)
				}
				ids[cid] = kind
				if !groups[dstr(c, "group")] {
					bad("%s %s: unknown group %s", kind, cid, dstr(c, "group"))
				}
				for _, f := range dlist(c, "families") {
					if !s.exists(ctx, `SELECT EXISTS (SELECT 1 FROM families WHERE code = $1)`, f) {
						bad("%s %s: unknown family %v", kind, cid, f)
					}
				}
			}
		}
		// What models and tasks use must stay.
		rows, err := s.db.Query(ctx, `
			SELECT DISTINCT k, 'features', id FROM models, jsonb_object_keys(coalesce(doc->'features', '{}')) k
			UNION SELECT DISTINCT k, 'specs', id FROM models, jsonb_object_keys(coalesce(doc->'specs', '{}')) k
			UNION SELECT DISTINCT e, 'features', 'task ' || id FROM tasks, jsonb_array_elements_text(coalesce(config->'exercises', '[]')) e`)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var cid, kind, user string
			if err := rows.Scan(&cid, &kind, &user); err != nil {
				rows.Close()
				return nil, err
			}
			if ids[cid] != kind {
				bad("%s is still used by %s", cid, user)
			}
		}
		rows.Close()
	case "licences":
		uses := map[string]bool{}
		for _, u := range dlist(d, "uses") {
			uses[dstr(dobj(u), "id")] = true
		}
		have := map[string]bool{}
		for _, x := range dlist(d, "licences") {
			l := dobj(x)
			lid := dstr(l, "id")
			if have[lid] {
				bad("duplicate licence %s", lid)
			}
			have[lid] = true
			terms := dobj(l["terms"])
			for u := range uses {
				if terms[u] == nil {
					bad("licence %s does not answer %s", lid, u)
				}
			}
			for u := range terms {
				if !uses[u] {
					bad("licence %s: unknown use %s", lid, u)
				}
			}
		}
		rows, err := s.db.Query(ctx, `SELECT id, doc->'terms'->>'licence', coalesce(doc->'terms'->'exceptions', '{}') FROM models WHERE doc ? 'terms'`)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var mid, lic string
			var exc []byte
			if err := rows.Scan(&mid, &lic, &exc); err != nil {
				rows.Close()
				return nil, err
			}
			if !have[lic] {
				bad("licence %s is still used by %s", lic, mid)
			}
			var e map[string]any
			_ = json.Unmarshal(exc, &e)
			for u := range e {
				if !uses[u] {
					bad("use %s is still used by %s's exceptions", u, mid)
				}
			}
		}
		rows.Close()
	}
	return errs, nil
}

// toSchemaValue: the validator wants JSON-decoded values; json.Number is accepted as is.
func toSchemaValue(d catalogDoc) any { return map[string]any(d) }

// resolveTerms: a model's licence terms for the web, the licence's answer to each use with
// the model's exceptions in their place (as `mib sync` resolved them before the move).
func resolveTerms(t catalogDoc, reg catalogDoc) any {
	var l catalogDoc
	for _, x := range dlist(reg, "licences") {
		if dstr(dobj(x), "id") == dstr(t, "licence") {
			l = dobj(x)
		}
	}
	if l == nil {
		return t
	}
	exc := dobj(t["exceptions"])
	terms := dobj(l["terms"])
	var uses []any
	for _, x := range dlist(reg, "uses") {
		u := dobj(x)
		uid := dstr(u, "id")
		row := catalogDoc{"id": uid, "group": u["group"], "label": u["label"], "definition": strings.TrimSpace(dstr(u, "definition"))}
		if own := dobj(exc[uid]); own != nil {
			for k, v := range own {
				row[k] = v
			}
			row["exception"] = true
		} else {
			for k, v := range dobj(terms[uid]) {
				row[k] = v
			}
		}
		uses = append(uses, row)
	}
	conditions := l["conditions"]
	if conditions == nil {
		conditions = []any{}
	}
	out := catalogDoc{
		"licence": catalogDoc{"id": l["id"], "name": l["name"], "kind": l["kind"], "url": l["url"], "summary": strings.TrimSpace(dstr(l, "summary")), "conditions": conditions},
		"uses":    uses,
	}
	if n := dstr(t, "note"); n != "" {
		out["note"] = strings.TrimSpace(n)
	}
	if src, ok := t["source"]; ok {
		out["source"] = src
	}
	if a, ok := t["as_of"]; ok {
		out["as_of"] = a
	} else if a, ok := l["as_of"]; ok {
		out["as_of"] = a
	} else {
		out["as_of"] = nil
	}
	return out
}

func without(d catalogDoc, keys ...string) catalogDoc {
	out := catalogDoc{}
	for k, v := range d {
		if !slices.Contains(keys, k) {
			out[k] = v
		}
	}
	return out
}

// materialize writes a document and the columns derived from it, in one transaction.
func materialize(ctx context.Context, tx pgx.Tx, kind string, d catalogDoc, licences catalogDoc) error {
	id, name := dstr(d, "id"), dstr(d, "name")
	switch kind {
	case "vendor":
		_, err := tx.Exec(ctx, `INSERT INTO vendors (id, name, meta, doc) VALUES ($1, $2, $3, $4)
			ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, meta = EXCLUDED.meta, doc = EXCLUDED.doc, updated_at = now()`,
			id, name, without(d, "id", "name"), d)
		return err
	case "model":
		meta := without(d, "id", "vendor", "name", "weights")
		if t := dobj(d["terms"]); t != nil {
			meta["terms"] = resolveTerms(t, licences)
		}
		var created time.Time
		err := tx.QueryRow(ctx, `INSERT INTO models (id, vendor_id, name, weights, meta, doc) VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (id) DO UPDATE SET vendor_id = EXCLUDED.vendor_id, name = EXCLUDED.name, weights = EXCLUDED.weights,
				meta = EXCLUDED.meta, doc = EXCLUDED.doc, updated_at = now()
			RETURNING created_at`, id, dstr(d, "vendor"), name, dstr(d, "weights"), meta, d).Scan(&created)
		if err != nil {
			return err
		}
		// The catalog shows what is new: added and updated, as git gave them before.
		_, err = tx.Exec(ctx, `UPDATE models SET meta = meta || jsonb_build_object('added', to_char(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
			'updated', to_char(updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')) WHERE id = $1`, id)
		return err
	case "service":
		if _, err := tx.Exec(ctx, `INSERT INTO services (id, name, meta, doc) VALUES ($1, $2, $3, $4)
			ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, meta = EXCLUDED.meta, doc = EXCLUDED.doc, updated_at = now()`,
			id, name, without(d, "id", "name", "offers"), d); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM service_offers WHERE service_id = $1`, id); err != nil {
			return err
		}
		for i, x := range dlist(d, "offers") {
			o := dobj(x)
			if _, err := tx.Exec(ctx, `INSERT INTO service_offers (service_id, model_id, sort, meta) VALUES ($1, $2, $3, $4)`,
				id, dstr(o, "model"), i, without(o, "model")); err != nil {
				return err
			}
		}
	case "dataset", "paper":
		_, err := tx.Exec(ctx, `INSERT INTO `+tableOf(kind)+` (id, name, meta, doc) VALUES ($1, $2, $3, $4)
			ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, meta = EXCLUDED.meta, doc = EXCLUDED.doc, updated_at = now()`,
			id, name, without(d, "id", "name"), d)
		return err
	}
	return nil
}

// materializeRegistry writes a registry and what depends on it.
func materializeRegistry(ctx context.Context, tx pgx.Tx, id string, d catalogDoc) error {
	if _, err := tx.Exec(ctx, `INSERT INTO catalog_registries (id, doc) VALUES ($1, $2)
		ON CONFLICT (id) DO UPDATE SET doc = EXCLUDED.doc, updated_at = now()`, id, d); err != nil {
		return err
	}
	switch id {
	case "capabilities":
		var groups, caps []string
		for i, x := range dlist(d, "groups") {
			g := dobj(x)
			groups = append(groups, dstr(g, "id"))
			if _, err := tx.Exec(ctx, `INSERT INTO capability_groups (id, label, sort) VALUES ($1, $2, $3)
				ON CONFLICT (id) DO UPDATE SET label = EXCLUDED.label, sort = EXCLUDED.sort`, dstr(g, "id"), dstr(g, "label"), i); err != nil {
				return err
			}
		}
		i := 0
		for _, kind := range []string{"features", "specs"} {
			for _, x := range dlist(d, kind) {
				c := dobj(x)
				fam := []string{}
				for _, f := range dlist(c, "families") {
					fam = append(fam, fmt.Sprint(f))
				}
				var typ, unit *string
				if t := dstr(c, "type"); t != "" {
					typ = &t
				}
				if u := dstr(c, "unit"); u != "" {
					unit = &u
				}
				caps = append(caps, dstr(c, "id"))
				if _, err := tx.Exec(ctx, `INSERT INTO capabilities (id, kind, grp, label, definition, families, type, unit, sort)
					VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
					ON CONFLICT (id) DO UPDATE SET kind = EXCLUDED.kind, grp = EXCLUDED.grp, label = EXCLUDED.label,
						definition = EXCLUDED.definition, families = EXCLUDED.families, type = EXCLUDED.type, unit = EXCLUDED.unit, sort = EXCLUDED.sort`,
					dstr(c, "id"), strings.TrimSuffix(kind, "s"), dstr(c, "group"), dstr(c, "label"), strings.TrimSpace(dstr(c, "definition")), fam, typ, unit, i); err != nil {
					return err
				}
				i++
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM capabilities WHERE NOT (id = ANY($1))`, caps); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM capability_groups WHERE NOT (id = ANY($1))`, groups)
		return err
	case "licences":
		// Every model's resolved terms follow its licence.
		rows, err := tx.Query(ctx, `SELECT doc FROM models WHERE doc ? 'terms'`)
		if err != nil {
			return err
		}
		var docs []catalogDoc
		for rows.Next() {
			var raw []byte
			if err := rows.Scan(&raw); err != nil {
				rows.Close()
				return err
			}
			var md catalogDoc
			if err := decodeDoc(raw, &md); err != nil {
				rows.Close()
				return err
			}
			docs = append(docs, md)
		}
		rows.Close()
		for _, md := range docs {
			if _, err := tx.Exec(ctx, `UPDATE models SET meta = jsonb_set(meta, '{terms}', $2) WHERE id = $1`,
				dstr(md, "id"), resolveTerms(dobj(md["terms"]), d)); err != nil {
				return err
			}
		}
	}
	return nil
}

// ── Handlers ─────────────────────────────────────────────────────

// requireCatalog: an editor's session, or an API key with the 'catalog' scope.
func (s *Server) requireCatalog(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if key, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok && strings.HasPrefix(key, apiKeyPrefix) {
			u := &user{}
			var keyID string
			err := s.db.QueryRow(r.Context(), `SELECT k.id::text, u.id::text, u.username, u.kind, u.display_name
				FROM api_keys k JOIN users u ON u.id = k.user_id
				WHERE k.key_hash = $1 AND k.revoked_at IS NULL AND k.scope = 'catalog'`, hashToken(key)).Scan(&keyID, &u.ID, &u.Username, &u.Kind, &u.Name)
			if isNotFound(err) {
				writeErr(w, http.StatusUnauthorized, "bad_key", "This key is unknown, revoked, or not a catalog key (make one with mib catalog key).")
				return
			} else if err != nil {
				s.internal(w, err)
				return
			}
			_, _ = s.db.Exec(r.Context(), `UPDATE api_keys SET last_used_at = now() WHERE id = $1`, keyID)
			h(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, u)))
			return
		}
		s.requireAdmin(h)(w, r)
	}
}

func catalogPath(r *http.Request) (kind, id string, ok bool) {
	kind, id = r.PathValue("kind"), strings.Trim(r.PathValue("id"), "/")
	if kind == "registry" {
		_, ok = registrySchemas[id]
		return kind, id, ok
	}
	_, ok = catKinds[kind]
	return kind, id, ok && id != ""
}

type catalogItem struct {
	Kind      string    `json:"kind"`
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// adminCatalog: every entry (newest change first), and the latest revisions.
func (s *Server) adminCatalog(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(r.Context(), `
		SELECT 'vendor', id, name, updated_at FROM vendors
		UNION ALL SELECT 'model', id, name, updated_at FROM models
		UNION ALL SELECT 'service', id, name, updated_at FROM services
		UNION ALL SELECT 'dataset', id, name, updated_at FROM datasets
		UNION ALL SELECT 'paper', id, name, updated_at FROM papers
		UNION ALL SELECT 'registry', id, initcap(id), updated_at FROM catalog_registries
		ORDER BY 4 DESC, 2`)
	if err != nil {
		s.internal(w, err)
		return
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (catalogItem, error) {
		var it catalogItem
		return it, row.Scan(&it.Kind, &it.ID, &it.Name, &it.UpdatedAt)
	})
	if err != nil {
		s.internal(w, err)
		return
	}
	recent, err := s.revisions(r.Context(), "", "", 30)
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "recent": recent})
}

// adminCatalogGet: one document, with when it last changed (send it back as base when saving).
func (s *Server) adminCatalogGet(w http.ResponseWriter, r *http.Request) {
	kind, id, ok := catalogPath(r)
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "No such kind of catalog entry.")
		return
	}
	q := `SELECT doc, updated_at FROM ` + tableOf(kind) + ` WHERE id = $1`
	var raw []byte
	var at time.Time
	err := s.db.QueryRow(r.Context(), q, id).Scan(&raw, &at)
	if isNotFound(err) || (err == nil && raw == nil) {
		writeErr(w, http.StatusNotFound, "not_found", "No such entry.")
		return
	} else if err != nil {
		s.internal(w, err)
		return
	}
	var d catalogDoc
	if err := decodeDoc(raw, &d); err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"kind": kind, "id": id, "doc": d, "updatedAt": at})
}

func tableOf(kind string) string {
	if kind == "registry" {
		return "catalog_registries"
	}
	return catKinds[kind].table
}

type catalogSave struct {
	Doc    catalogDoc `json:"doc"`
	Note   string     `json:"note"`
	Source string     `json:"source"`
	// Base: the updatedAt the editor started from; a save over someone else's newer change is refused.
	Base *time.Time `json:"base"`
	// Check: only validate.
	Check bool `json:"check"`
}

func readCatalogSave(r *http.Request) (catalogSave, error) {
	var in catalogSave
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	dec.UseNumber()
	dec.DisallowUnknownFields()
	return in, dec.Decode(&in)
}

// adminCatalogPut creates or replaces an entry, or (check) only says what is wrong with it.
func (s *Server) adminCatalogPut(w http.ResponseWriter, r *http.Request) {
	kind, id, ok := catalogPath(r)
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "No such kind of catalog entry.")
		return
	}
	in, err := readCatalogSave(r)
	if err != nil || in.Doc == nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "Send {doc, note, source}.")
		return
	}
	in.Note, in.Source = strings.TrimSpace(in.Note), strings.TrimSpace(in.Source)
	if kind == "registry" {
		in.Doc["id"] = id // registries carry no id of their own
	}
	errs, warns, err := s.checkDoc(r.Context(), kind, id, in.Doc)
	if err != nil {
		s.internal(w, err)
		return
	}
	if in.Check || len(errs) > 0 {
		status := http.StatusOK
		if len(errs) > 0 && !in.Check {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, map[string]any{"errors": orEmpty(errs), "warnings": orEmpty(warns)})
		return
	}
	if len(in.Note) > 1000 || len(in.Source) > 2000 {
		writeErr(w, http.StatusBadRequest, "bad_request", "Keep the note to 1,000 characters and the source to 2,000.")
		return
	}
	if kind != "registry" && in.Source == "" {
		writeErr(w, http.StatusBadRequest, "need_source", "Say where this comes from: the source's address, or a few words.")
		return
	}
	u := userFrom(r)
	ctx := r.Context()
	tx, err := s.db.Begin(ctx)
	if err != nil {
		s.internal(w, err)
		return
	}
	defer tx.Rollback(ctx)
	var before []byte
	var at time.Time
	err = tx.QueryRow(ctx, `SELECT doc, updated_at FROM `+tableOf(kind)+` WHERE id = $1 FOR UPDATE`, id).Scan(&before, &at)
	if err != nil && !isNotFound(err) {
		s.internal(w, err)
		return
	}
	if before != nil && in.Base != nil && !at.Equal(*in.Base) {
		writeErr(w, http.StatusConflict, "changed", "Someone saved this entry after you opened it: reload it and make your change again.")
		return
	}
	if kind == "registry" {
		delete(in.Doc, "id")
	}
	if now, _ := json.Marshal(in.Doc); before != nil && jsonEqual(before, now) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "action": "unchanged", "warnings": orEmpty(warns)})
		return
	}
	if kind == "registry" {
		err = materializeRegistry(ctx, tx, id, in.Doc)
	} else {
		var licences catalogDoc
		if licences, err = s.registry(ctx, "licences"); err == nil {
			err = materialize(ctx, tx, kind, in.Doc, licences)
		}
	}
	if err != nil {
		s.internal(w, err)
		return
	}
	action := "update"
	if before == nil {
		action = "create"
	}
	if _, err := tx.Exec(ctx, `INSERT INTO catalog_revisions (kind, item_id, action, user_id, source, note, before, after)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, kind, id, action, u.ID, in.Source, in.Note, nullJSON(before), in.Doc); err != nil {
		s.internal(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		s.internal(w, err)
		return
	}
	s.cache.forget()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "action": action, "warnings": orEmpty(warns)})
}

func orEmpty(x []string) []string {
	if x == nil {
		return []string{}
	}
	return x
}

func nullJSON(b []byte) any {
	if b == nil {
		return nil
	}
	return json.RawMessage(b)
}

// adminCatalogDelete removes an entry nothing depends on.
func (s *Server) adminCatalogDelete(w http.ResponseWriter, r *http.Request) {
	kind, id, ok := catalogPath(r)
	if !ok || kind == "registry" {
		writeErr(w, http.StatusNotFound, "not_found", "No such kind of catalog entry.")
		return
	}
	var in struct {
		Note string `json:"note"`
	}
	_ = readJSON(r, &in)
	ctx := r.Context()
	var users []string
	q := map[string]string{
		"vendor":  `SELECT 'model ' || id FROM models WHERE vendor_id = $1 UNION ALL SELECT 'service ' || id FROM services WHERE doc->>'vendor' = $1 UNION ALL SELECT 'dataset ' || id FROM datasets WHERE doc->>'vendor' = $1 UNION ALL SELECT 'paper ' || id FROM papers WHERE doc->'vendors' ? $1`,
		"model":   `SELECT 'system ' || id FROM systems WHERE model_id = $1 UNION ALL SELECT 'service ' || service_id FROM service_offers WHERE model_id = $1 UNION ALL SELECT 'model ' || id FROM models WHERE doc->'relations' @> jsonb_build_array(jsonb_build_object('model', $1::text)) UNION ALL SELECT 'paper ' || id FROM papers WHERE doc->'models' ? $1`,
		"service": `SELECT 'system ' || id FROM systems WHERE meta->>'service' = $1 UNION ALL SELECT 'service ' || id FROM services WHERE doc->'built_on' ? $1 OR doc->'related' ? $1`,
		"dataset": `SELECT 'model ' || id FROM models WHERE doc->'training'->'datasets' @> jsonb_build_array(jsonb_build_object('dataset', $1::text)) UNION ALL SELECT 'paper ' || id FROM papers WHERE doc->'datasets' ? $1`,
		"paper":   `SELECT 'news ' || slug FROM news WHERE '/papers/' || $1 = ANY(related)`,
	}[kind]
	rows, err := s.db.Query(ctx, q, id)
	if err != nil {
		s.internal(w, err)
		return
	}
	for rows.Next() {
		var u string
		_ = rows.Scan(&u)
		users = append(users, u)
	}
	rows.Close()
	if len(users) > 0 {
		sort.Strings(users)
		writeErr(w, http.StatusConflict, "in_use", "Still used by "+strings.Join(users, ", ")+".")
		return
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		s.internal(w, err)
		return
	}
	defer tx.Rollback(ctx)
	var before []byte
	err = tx.QueryRow(ctx, `DELETE FROM `+tableOf(kind)+` WHERE id = $1 RETURNING doc`, id).Scan(&before)
	if isNotFound(err) {
		writeErr(w, http.StatusNotFound, "not_found", "No such entry.")
		return
	} else if err != nil {
		var pe interface{ SQLState() string }
		if errors.As(err, &pe) && pe.SQLState() == "23503" {
			writeErr(w, http.StatusConflict, "in_use", "Other records (outputs, votes) still refer to it.")
			return
		}
		s.internal(w, err)
		return
	}
	if _, err := tx.Exec(ctx, `INSERT INTO catalog_revisions (kind, item_id, action, user_id, note, before)
		VALUES ($1, $2, 'delete', $3, $4, $5)`, kind, id, userFrom(r).ID, strings.TrimSpace(in.Note), nullJSON(before)); err != nil {
		s.internal(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		s.internal(w, err)
		return
	}
	s.cache.forget()
	w.WriteHeader(http.StatusNoContent)
}

var mediaName = regexp.MustCompile(`[^a-z0-9._-]+`)

var uploadTypes = map[string]string{"image/png": ".png", "image/jpeg": ".jpg", "image/webp": ".webp", "image/svg+xml": ".svg"}

// adminCatalogMedia stores an uploaded logo or screenshot and answers with its file name,
// for the document's logo or screenshots. Names carry a content hash, so a replaced image
// gets a new name (media is cached for a year).
func (s *Server) adminCatalogMedia(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 6<<20)
	if err := r.ParseMultipartForm(6 << 20); err != nil {
		writeErr(w, http.StatusBadRequest, "too_large", "Images are at most 5 MB.")
		return
	}
	kind, service := r.FormValue("kind"), r.FormValue("service")
	f, hdr, err := r.FormFile("file")
	if err != nil || (kind != "logo" && kind != "screenshot") || (kind == "screenshot" && !s.exists(r.Context(), `SELECT EXISTS (SELECT 1 FROM services WHERE id = $1)`, service)) {
		writeErr(w, http.StatusBadRequest, "bad_request", "Send a file, with kind logo, or kind screenshot and the service it shows.")
		return
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		s.internal(w, err)
		return
	}
	ct := http.DetectContentType(data)
	if strings.HasSuffix(strings.ToLower(hdr.Filename), ".svg") && strings.Contains(string(data[:min(len(data), 1024)]), "<svg") {
		ct = "image/svg+xml"
	}
	ext, ok := uploadTypes[strings.Split(ct, ";")[0]]
	if !ok {
		writeErr(w, http.StatusBadRequest, "bad_type", "Logos and screenshots are PNG, JPEG, WebP or SVG.")
		return
	}
	if kind == "logo" && len(data) > 1<<20 {
		writeErr(w, http.StatusBadRequest, "too_large", "A logo is at most 1 MB.")
		return
	}
	base := mediaName.ReplaceAllString(strings.ToLower(strings.TrimSuffix(hdr.Filename, filepath.Ext(hdr.Filename))), "-")
	base = strings.Trim(base, "-.")
	if base == "" {
		base = kind
	}
	if len(base) > 48 {
		base = base[:48]
	}
	name := fmt.Sprintf("%s-%s%s", base, fmt.Sprintf("%x", hashToken(string(data)))[:8], ext)
	key := "catalog/logos/" + name
	if kind == "screenshot" {
		key = "catalog/screenshots/" + service + "/" + name
	}
	if err := s.writeMedia(key, data); err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"file": name, "url": mediaURL(key)})
}

type catalogRevision struct {
	ID      int64           `json:"id"`
	Kind    string          `json:"kind"`
	ItemID  string          `json:"itemId"`
	Name    string          `json:"name"`
	Action  string          `json:"action"`
	By      *string         `json:"by"`
	ByName  *string         `json:"byName"`
	ByKind  *string         `json:"byKind"`
	Source  string          `json:"source"`
	Note    string          `json:"note"`
	Changed []string        `json:"changed"`
	At      time.Time       `json:"at"`
	Before  json.RawMessage `json:"before,omitempty"`
	After   json.RawMessage `json:"after,omitempty"`
}

// revisions: newest first, for one entry or (kind empty) the whole catalog; with which
// top-level fields each changed.
func (s *Server) revisions(ctx context.Context, kind, id string, limit int) ([]catalogRevision, error) {
	rows, err := s.db.Query(ctx, `
		SELECT r.id, r.kind, r.item_id, coalesce(r.after->>'name', r.before->>'name', r.item_id), r.action, u.username, u.display_name, u.kind, r.source, r.note, r.created_at,
			coalesce(r.before, 'null'), coalesce(r.after, 'null')
		FROM catalog_revisions r LEFT JOIN users u ON u.id = r.user_id
		WHERE ($1 = '' OR (r.kind = $1 AND r.item_id = $2))
		ORDER BY r.created_at DESC, r.id DESC LIMIT $3`, kind, id, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (catalogRevision, error) {
		var c catalogRevision
		var before, after []byte
		err := row.Scan(&c.ID, &c.Kind, &c.ItemID, &c.Name, &c.Action, &c.By, &c.ByName, &c.ByKind, &c.Source, &c.Note, &c.At, &before, &after)
		c.Changed = changedKeys(before, after)
		return c, err
	})
}

func changedKeys(before, after []byte) []string {
	var a, b map[string]json.RawMessage
	_ = json.Unmarshal(before, &a)
	_ = json.Unmarshal(after, &b)
	keys := map[string]bool{}
	for k, v := range a {
		if w, ok := b[k]; !ok || !jsonEqual(v, w) {
			keys[k] = true
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			keys[k] = true
		}
	}
	out := make([]string, 0, len(keys))
	for k := range keys {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func jsonEqual(x, y json.RawMessage) bool {
	var a, b any
	if json.Unmarshal(x, &a) != nil || json.Unmarshal(y, &b) != nil {
		return string(x) == string(y)
	}
	ax, _ := json.Marshal(a)
	bx, _ := json.Marshal(b)
	return string(ax) == string(bx)
}

// catalogHistory: an entry's public history (GET /api/catalog/history?kind=model&id=suno/v5).
func (s *Server) catalogHistory(w http.ResponseWriter, r *http.Request) {
	kind, id := r.URL.Query().Get("kind"), r.URL.Query().Get("id")
	if id == "" {
		s.catalogChanges(w, r)
		return
	}
	if _, ok := catKinds[kind]; !ok && kind != "registry" {
		writeErr(w, http.StatusBadRequest, "bad_request", "Say which entry: ?kind=model&id=vendor/name.")
		return
	}
	list, err := s.revisions(r.Context(), kind, id, 200)
	if err != nil {
		s.internal(w, err)
		return
	}
	if !seesPapers(r) && kind == "paper" {
		list = []catalogRevision{}
	}
	if !seesDatasets(r) {
		list = slices.DeleteFunc(list, onlyHidden)
		for i := range list {
			field := hiddenField[list[i].Kind]
			list[i].Changed = slices.DeleteFunc(list[i].Changed, func(k string) bool { return k == field })
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": list})
}

// onlyHidden: whether a revision holds nothing for those who don't see datasets.
func onlyHidden(c catalogRevision) bool {
	field := hiddenField[c.Kind]
	return c.Kind == "dataset" || (field != "" && c.Action == "update" && slices.Equal(c.Changed, []string{field}))
}

// catalogChanges: the latest changes across the directory (GET /api/catalog/history with no
// id), newest first, for the public "Latest directory changes" page. ?kind= narrows it to
// vendors, models, services, datasets or papers; ?before=<revision id> pages back;
// ?added keeps only the additions of entries that are still listed. The one-time import
// from git is left out: it is not a change. Datasets, papers and edits of training data come only
// for those who see them (publicRevision).
type catalogChange struct {
	catalogRevision
	Logo   *string         `json:"logo"`            // the maker's logo, for the row
	Vendor *string         `json:"vendor"`          // the maker's id (models and services)
	Kinds  json.RawMessage `json:"kinds,omitempty"` // a service's kinds: whether it shows under Services, Apps or Hardware
}

func (s *Server) catalogChanges(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	kind := q.Get("kind")
	if _, ok := catKinds[kind]; !ok && kind != "" {
		writeErr(w, http.StatusBadRequest, "bad_request", "kind is vendor, model, service, dataset or paper.")
		return
	}
	before, _ := strconv.ParseInt(q.Get("before"), 10, 64)
	added := q.Has("added")
	const limit = 60
	rows, err := s.db.Query(r.Context(), `
		SELECT r.id, r.kind, r.item_id, coalesce(r.after->>'name', r.before->>'name', r.item_id), r.action, u.username, u.display_name, u.kind,
			r.source, r.note, r.created_at, coalesce(r.before, 'null'), coalesce(r.after, 'null'),
			coalesce(v.doc->>'logo', coalesce(r.after, r.before)->>'logo'), CASE WHEN r.kind = 'vendor' THEN NULL ELSE coalesce(r.after, r.before)->>'vendor' END,
			CASE WHEN r.kind = 'service' THEN coalesce(r.after, r.before)->'kinds' END
		FROM catalog_revisions r
		LEFT JOIN users u ON u.id = r.user_id
		LEFT JOIN vendors v ON v.id = CASE WHEN r.kind = 'vendor' THEN r.item_id ELSE coalesce(coalesce(r.after, r.before)->>'vendor', coalesce(r.after, r.before)->'vendors'->>0, r.item_id) END
		WHERE r.action <> 'import' AND r.kind <> 'registry' AND ($1 = '' OR r.kind = $1) AND `+publicRevision("$4", "$5")+` AND ($2 = 0 OR r.id < $2)
			AND (NOT $6::bool OR (r.action = 'create' AND NOT EXISTS (
				SELECT 1 FROM catalog_revisions d WHERE d.kind = r.kind AND d.item_id = r.item_id AND d.id > r.id AND d.action = 'delete')))
		ORDER BY r.id DESC LIMIT $3`, kind, before, limit+1, seesDatasets(r), seesPapers(r), added)
	if err != nil {
		s.internal(w, err)
		return
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (catalogChange, error) {
		var c catalogChange
		var b, a []byte
		err := row.Scan(&c.ID, &c.Kind, &c.ItemID, &c.Name, &c.Action, &c.By, &c.ByName, &c.ByKind, &c.Source, &c.Note, &c.At, &b, &a, &c.Logo, &c.Vendor, &c.Kinds)
		if !seesDatasets(r) {
			b, a = withoutHidden(c.Kind, b), withoutHidden(c.Kind, a)
		}
		c.Changed = changedKeys(b, a)
		return c, err
	})
	if err != nil {
		s.internal(w, err)
		return
	}
	var next *int64
	if len(list) > limit {
		list = list[:limit]
		next = &list[limit-1].ID
	}
	var counts struct{ Day, Week, Month int }
	_ = s.db.QueryRow(r.Context(), `SELECT count(*) FILTER (WHERE created_at > now() - interval '1 day'),
		count(*) FILTER (WHERE created_at > now() - interval '7 days'), count(*) FILTER (WHERE created_at > now() - interval '30 days')
		FROM catalog_revisions r WHERE action <> 'import' AND kind <> 'registry' AND `+publicRevision("$1", "$2"), seesDatasets(r), seesPapers(r)).Scan(&counts.Day, &counts.Week, &counts.Month)
	writeJSON(w, http.StatusOK, map[string]any{"items": list, "next": next, "counts": map[string]int{"day": counts.Day, "week": counts.Week, "month": counts.Month}})
}

// catalogRevisionGet: one revision with the document before and after.
func (s *Server) catalogRevisionGet(w http.ResponseWriter, r *http.Request) {
	var c catalogRevision
	var before, after []byte
	err := s.db.QueryRow(r.Context(), `
		SELECT r.id, r.kind, r.item_id, coalesce(r.after->>'name', r.before->>'name', r.item_id), r.action, u.username, u.display_name, u.kind, r.source, r.note, r.created_at, r.before, r.after
		FROM catalog_revisions r LEFT JOIN users u ON u.id = r.user_id WHERE r.id::text = $1`, r.PathValue("id")).
		Scan(&c.ID, &c.Kind, &c.ItemID, &c.Name, &c.Action, &c.By, &c.ByName, &c.ByKind, &c.Source, &c.Note, &c.At, &before, &after)
	if isNotFound(err) {
		writeErr(w, http.StatusNotFound, "not_found", "No such revision.")
		return
	} else if err != nil {
		s.internal(w, err)
		return
	}
	if c.Kind == "paper" && !seesPapers(r) {
		writeErr(w, http.StatusNotFound, "not_found", "No such revision.")
		return
	}
	if !seesDatasets(r) {
		c.Changed = changedKeys(before, after)
		if onlyHidden(c) {
			writeErr(w, http.StatusNotFound, "not_found", "No such revision.")
			return
		}
		before, after = withoutHidden(c.Kind, before), withoutHidden(c.Kind, after)
	}
	c.Before, c.After, c.Changed = before, after, changedKeys(before, after)
	writeJSON(w, http.StatusOK, c)
}

// catalogExport: the whole catalog as documents (GET /api/data/catalog.json), open data.
func (s *Server) catalogExport(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{"license": "CC BY 4.0", "exported": time.Now().UTC().Format(time.RFC3339)}
	for kind, k := range catKinds {
		// Open data: what only admins see stays out, also for them.
		if (kind == "dataset" && !datasetsPublic) || (kind == "paper" && !papersPublic) {
			continue
		}
		rows, err := s.db.Query(r.Context(), `SELECT doc FROM `+k.table+` WHERE doc IS NOT NULL ORDER BY id`)
		if err != nil {
			s.internal(w, err)
			return
		}
		docs := []json.RawMessage{}
		for rows.Next() {
			var raw []byte
			_ = rows.Scan(&raw)
			if !datasetsPublic {
				raw = withoutHidden(kind, raw)
			}
			docs = append(docs, raw)
		}
		rows.Close()
		out[k.table] = docs
	}
	regs := map[string]json.RawMessage{}
	rows, err := s.db.Query(r.Context(), `SELECT id, doc FROM catalog_registries`)
	if err != nil {
		s.internal(w, err)
		return
	}
	for rows.Next() {
		var id string
		var raw []byte
		_ = rows.Scan(&id, &raw)
		regs[id] = raw
	}
	rows.Close()
	out["registries"] = regs
	writeJSON(w, http.StatusOK, out)
}
