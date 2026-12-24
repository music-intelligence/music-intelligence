package exports

import (
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	_ "modernc.org/sqlite"
)

const dumpPrefix = "music-intelligence-"

// A table of the dump. Every column is named here on purpose: a column added to
// the database stays private until someone adds it to this list. Accounts, votes,
// chat and drafts have no table at all.
type table struct {
	name, about, sql string
	// catalog: the kind of catalog entry in the last column (doc), filtered to what is public.
	catalog string
}

const stamp = `'YYYY-MM-DD"T"HH24:MI:SS"Z"'`

var tables = []table{
	{name: "families", about: "Benchmark families",
		sql: `SELECT code, slug, title, area, status, phase, summary, to_json(tracks)::text AS tracks FROM families ORDER BY sort`},
	{name: "protocols", about: "How votes are asked for and counted",
		sql: `SELECT id, config::text AS config FROM protocols ORDER BY id`},
	{name: "tasks", about: "What systems are asked to do",
		sql: `SELECT id, family_code, title, protocol, config::text AS config FROM tasks ORDER BY id`},
	{name: "brief_pools", about: "Sets of briefs",
		sql: `SELECT id, title, description, owner FROM brief_pools ORDER BY id`},
	{name: "brief_releases", about: "Frozen versions of a pool and the briefs in them",
		sql: `SELECT pool, version, frozen::text AS frozen, to_json(briefs)::text AS briefs FROM brief_releases ORDER BY pool, version`},
	{name: "briefs", about: "The requests: prompts, lyrics, scores",
		sql: `SELECT id, pool, title, prompt, sha256, meta::text AS meta FROM briefs ORDER BY id`},
	{name: "systems", about: "The systems under test",
		sql: `SELECT id, name, provider, model_id, variant, weights, meta->>'url' AS url, meta->>'access' AS access,
			meta->>'licence' AS licence, meta->>'description' AS description FROM systems ORDER BY id`},
	{name: "experiments", about: "Which systems meet on which task",
		sql: `SELECT id, task_id, status, to_json(systems)::text AS systems, config::text AS config FROM experiments ORDER BY id`},
	{name: "takes", about: "Every take; file is its path in the torrent",
		sql: `SELECT id::text AS id, experiment_id, system_id, brief_id, take, NULL::text AS file, duration_s, lufs,
			source_sha256, meta->>'model_version' AS model_version, meta->>'generated_at' AS generated_at,
			meta->>'source_codec' AS source_codec, (meta->>'sample_rate')::float8 AS source_sample_rate, (meta->>'channels')::float8 AS source_channels,
			(meta->>'source_bit_rate')::float8 AS source_bit_rate, (meta->>'source_lufs')::float8 AS source_lufs,
			(meta->>'gain_db')::float8 AS gain_db, (meta->'checks')::text AS checks,
			to_char(created_at AT TIME ZONE 'UTC', ` + stamp + `) AS imported_at
			FROM outputs ORDER BY experiment_id, system_id, brief_id, take`},
	{name: "leaderboards", about: "Every computed ranking, oldest first",
		sql: `SELECT id, experiment_id, family_code, judges, method, votes, to_json(experiments)::text AS experiments, rows::text AS rows,
			to_char(computed_at AT TIME ZONE 'UTC', ` + stamp + `) AS computed_at FROM leaderboards ORDER BY id`},
	{name: "reference_scores", about: "Results of tests with known answers",
		sql: `SELECT experiment_id, system_id, results::text AS results, to_char(computed_at AT TIME ZONE 'UTC', ` + stamp + `) AS computed_at
			FROM reference_scores ORDER BY 1, 2`},
	{name: "vendors", about: "The directory: makers", catalog: "vendor",
		sql: `SELECT id, name, doc::text AS doc FROM vendors WHERE doc IS NOT NULL ORDER BY id`},
	{name: "models", about: "The directory: models", catalog: "model",
		sql: `SELECT id, vendor_id, name, weights, doc::text AS doc FROM models WHERE doc IS NOT NULL ORDER BY id`},
	{name: "services", about: "The directory: services, apps and hardware", catalog: "service",
		sql: `SELECT id, name, doc::text AS doc FROM services WHERE doc IS NOT NULL ORDER BY id`},
	{name: "datasets", about: "The directory: datasets", catalog: "dataset",
		sql: `SELECT id, name, doc::text AS doc FROM datasets WHERE doc IS NOT NULL ORDER BY id`},
	{name: "papers", about: "The directory: research papers", catalog: "paper",
		sql: `SELECT id, name, doc::text AS doc FROM papers WHERE doc IS NOT NULL ORDER BY id`},
	{name: "registries", about: "What the directory's capabilities and licences mean",
		sql: `SELECT id, doc::text AS doc FROM catalog_registries ORDER BY id`},
	{name: "news", about: "Published news",
		sql: `SELECT slug, kind, title, dek, body, section, source_name, source_url, to_json(related)::text AS related,
			to_char(published_at AT TIME ZONE 'UTC', ` + stamp + `) AS published_at FROM news WHERE status = 'published' ORDER BY published_at, id`},
}

// data is a table's rows as they go into the dump: nil, string, int64, float64 or bool.
type data struct {
	cols  []string
	types []string
	rows  [][]any
}

func (t table) read(ctx context.Context, tx pgx.Tx, cfg Config) (*data, error) {
	rows, err := tx.Query(ctx, t.sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	d := &data{}
	for _, f := range rows.FieldDescriptions() {
		d.cols = append(d.cols, f.Name)
		typ := "TEXT"
		switch f.DataTypeOID {
		case pgtype.Int2OID, pgtype.Int4OID, pgtype.Int8OID, pgtype.BoolOID:
			typ = "INTEGER"
		case pgtype.Float4OID, pgtype.Float8OID:
			typ = "REAL"
		}
		d.types = append(d.types, typ)
	}
	for rows.Next() {
		vs, err := rows.Values()
		if err != nil {
			return nil, err
		}
		if t.catalog != "" {
			last := len(vs) - 1
			doc, _ := vs[last].(string)
			pub, ok := []byte(nil), false
			if cfg.Catalog != nil {
				pub, ok = cfg.Catalog(t.catalog, []byte(doc))
			}
			if !ok {
				continue
			}
			vs[last] = string(pub)
		}
		d.rows = append(d.rows, vs)
	}
	return d, rows.Err()
}

// makeDump writes today's dump as one SQLite file and as a zip of CSV files.
// files: each take's path in the torrent, by its id.
func makeDump(ctx context.Context, tx pgx.Tx, cfg Config, files map[string]string) (*Dump, error) {
	dir := filepath.Join(cfg.Dir, "dump")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	now := time.Now().UTC().Truncate(time.Second)
	base := filepath.Join(dir, dumpPrefix+now.Format("2006-01-02"))
	raw := base + ".sqlite.part"
	for _, f := range []string{raw, raw + "-journal"} {
		if err := os.Remove(f); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}
	defer os.Remove(raw)

	db, err := sql.Open("sqlite", raw)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, `PRAGMA journal_mode = OFF; PRAGMA synchronous = OFF`); err != nil {
		return nil, err
	}
	zipTmp := base + ".csv.zip.part"
	zf, err := os.Create(zipTmp)
	if err != nil {
		return nil, err
	}
	defer os.Remove(zipTmp)
	defer zf.Close()
	zw := zip.NewWriter(zf)

	out := &Dump{At: now}
	about := [][]any{{"about", "The public data of Music Intelligence (https://musicintelligence.xyz): benchmark, takes, rankings, directory and news."},
		{"licence", "CC BY 4.0. Credit: Music Intelligence (musicintelligence.xyz), CC BY 4.0. Generated audio is not covered: the terms of the system that made it apply."},
		{"exported_at", now.Format(time.RFC3339)}}
	for _, t := range tables {
		d, err := t.read(ctx, tx, cfg)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", t.name, err)
		}
		if t.name == "takes" {
			id, file := slices.Index(d.cols, "id"), slices.Index(d.cols, "file")
			for _, r := range d.rows {
				if p := files[r[id].(string)]; p != "" {
					r[file] = p
				}
			}
		}
		if t.catalog != "" && len(d.rows) == 0 {
			continue // a part of the directory that is not public yet
		}
		if err := putTable(ctx, db, zw, t.name, d); err != nil {
			return nil, fmt.Errorf("%s: %w", t.name, err)
		}
		out.Tables = append(out.Tables, TableRow{t.name, len(d.rows)})
		about = append(about, []any{"table " + t.name, t.about})
	}
	if err := putTable(ctx, db, zw, "about", &data{cols: []string{"key", "value"}, types: []string{"TEXT", "TEXT"}, rows: about}); err != nil {
		return nil, err
	}
	if err := db.Close(); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	if err := zf.Close(); err != nil {
		return nil, err
	}
	gzTmp := base + ".sqlite.gz.part"
	defer os.Remove(gzTmp)
	if err := gzipFile(raw, gzTmp); err != nil {
		return nil, err
	}
	if out.SQLite, err = place(gzTmp, base+".sqlite.gz"); err != nil {
		return nil, err
	}
	if out.CSV, err = place(zipTmp, base+".csv.zip"); err != nil {
		return nil, err
	}
	for _, s := range []string{".sqlite.gz", ".csv.zip"} {
		if err := prune(dir, s, keepDumps); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func putTable(ctx context.Context, db *sql.DB, zw *zip.Writer, name string, d *data) error {
	defs, marks := make([]string, len(d.cols)), make([]string, len(d.cols))
	for i, c := range d.cols {
		defs[i], marks[i] = `"`+c+`" `+d.types[i], "?"
	}
	if _, err := db.ExecContext(ctx, `CREATE TABLE "`+name+`" (`+strings.Join(defs, ", ")+`)`); err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	ins, err := tx.PrepareContext(ctx, `INSERT INTO "`+name+`" VALUES (`+strings.Join(marks, ", ")+`)`)
	if err != nil {
		return err
	}
	defer ins.Close()
	f, err := zw.Create(name + ".csv")
	if err != nil {
		return err
	}
	cw := csv.NewWriter(f)
	if err := cw.Write(d.cols); err != nil {
		return err
	}
	rec := make([]string, len(d.cols))
	for _, r := range d.rows {
		if _, err := ins.ExecContext(ctx, r...); err != nil {
			return err
		}
		for i, v := range r {
			if rec[i] = ""; v != nil {
				rec[i] = fmt.Sprint(v)
			}
		}
		if err := cw.Write(rec); err != nil {
			return err
		}
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		return err
	}
	return tx.Commit()
}

func gzipFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	defer out.Close()
	gz, _ := gzip.NewWriterLevel(out, gzip.BestCompression)
	if _, err := io.Copy(gz, in); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	return out.Close()
}

// place moves a finished file to its name and describes it.
func place(tmp, path string) (File, error) {
	f, err := os.Open(tmp)
	if err != nil {
		return File{}, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return File{}, err
	}
	return File{filepath.Base(path), n, hex.EncodeToString(h.Sum(nil))}, os.Rename(tmp, path)
}
