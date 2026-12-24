package exports

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cenkalti/rain/v2/torrent"
	"github.com/jackc/pgx/v5"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

// testTx: a transaction on the development database, always rolled back.
func testTx(t *testing.T) pgx.Tx {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://mib@localhost:54329/mib?sslmode=disable"
	}
	ctx := context.Background()
	db, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Skipf("database not available: %v", err)
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(ctx); _ = db.Close(ctx) })
	// An empty outputs table that only this transaction sees, in place of the real one.
	if _, err := tx.Exec(ctx, `CREATE TEMP TABLE outputs (LIKE public.outputs INCLUDING DEFAULTS) ON COMMIT DROP`); err != nil {
		t.Fatal(err)
	}
	return tx
}

// addTake inserts a take with an original of its own; nil audio leaves the file out.
func addTake(t *testing.T, tx pgx.Tx, cfg Config, take int, audio []byte) string {
	t.Helper()
	ctx := context.Background()
	sum := sha256.Sum256(audio)
	var id, path, original string
	err := tx.QueryRow(ctx, `INSERT INTO outputs (experiment_id, system_id, brief_id, take, source_sha256, audio_key, duration_s, meta)
		SELECT e, s, b, $1, $2, $3, 1, jsonb_build_object('notes', 'private-note', 'generation', '{"secret":"private-record"}'::jsonb,
			'source_file', replace(s, '/', '__') || '/' || b || '-t' || $1::int || '.flac')
		FROM (SELECT (SELECT id FROM experiments ORDER BY id LIMIT 1) e, (SELECT id FROM systems ORDER BY id LIMIT 1) s, (SELECT id FROM briefs ORDER BY id LIMIT 1) b) x
		RETURNING id::text, `+takePath+`, experiment_id || '/' || (meta->>'source_file')`, take, hex.EncodeToString(sum[:]), fmt.Sprintf("audio/%d.m4a", take)).Scan(&id, &path, &original)
	if err != nil {
		t.Fatal(err)
	}
	if audio == nil {
		return path
	}
	writeTest(t, filepath.Join(cfg.OriginalsDir, original), audio)
	return path + ".flac"
}

func writeTest(t *testing.T, p string, b []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, b, 0o444); err != nil {
		t.Fatal(err)
	}
}

func mustTakes(t *testing.T, tx pgx.Tx, cfg Config) *takeSet {
	t.Helper()
	set, err := listTakes(context.Background(), tx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	return set
}

func testConfig(t *testing.T) Config {
	return Config{Dir: t.TempDir(), MediaDir: t.TempDir(), OriginalsDir: t.TempDir(), Torrent: TorrentLocal, Port: 27100, UploadKBps: 0,
		Catalog: func(kind string, doc []byte) ([]byte, bool) { return []byte(`{"public":true}`), kind != "dataset" }}
}

func TestDumpHoldsOnlyPublicData(t *testing.T) {
	tx, cfg, ctx := testTx(t), testConfig(t), context.Background()
	file := addTake(t, tx, cfg, 901, []byte("a"))
	if _, err := tx.Exec(ctx, `INSERT INTO news (kind, slug, title, dek, body, section, source_name, source_url, status)
		SELECT 'brief', 'zz-draft', 'private-draft', '', '', 'research', 'x', 'https://example.org/zz', 'draft'`); err != nil {
		t.Fatalf("draft: %v", err)
	}
	d, err := makeDump(ctx, tx, cfg, mustTakes(t, tx, cfg).files)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(cfg.Dir, "dump", d.SQLite.Name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := io.ReadAll(gz)
	if err != nil {
		t.Fatal(err)
	}
	for _, private := range []string{"private-note", "private-record", "private-draft"} {
		if bytes.Contains(raw, []byte(private)) {
			t.Errorf("the dump holds %s", private)
		}
	}
	path := filepath.Join(t.TempDir(), "d.sqlite")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	have := map[string]int{}
	for _, tr := range d.Tables {
		var n int
		if err := db.QueryRow(`SELECT count(*) FROM "` + tr.Name + `"`).Scan(&n); err != nil || n != tr.Rows {
			t.Errorf("%s: %d rows, reported %d (%v)", tr.Name, n, tr.Rows, err)
		}
		have[tr.Name] = n
	}
	var got string
	if err := db.QueryRow(`SELECT file FROM takes WHERE take = 901`).Scan(&got); err != nil || got != file {
		t.Errorf("takes.file is %q, the torrent has %q (%v)", got, file, err)
	}
	var outputs int
	_ = tx.QueryRow(ctx, `SELECT count(*) FROM outputs`).Scan(&outputs)
	if have["takes"] != outputs {
		t.Errorf("%d takes in the dump, %d in the database", have["takes"], outputs)
	}
	for _, no := range []string{"users", "battles", "sessions", "credentials", "identities", "chat_messages", "datasets"} {
		if _, ok := have[no]; ok {
			t.Errorf("the dump has %s", no)
		}
	}
	z, err := zip.OpenReader(filepath.Join(cfg.Dir, "dump", d.CSV.Name))
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	if len(z.File) != len(d.Tables)+1 {
		t.Errorf("%d CSV files for %d tables", len(z.File), len(d.Tables))
	}
}

// TestTorrent: every take goes in, others can download it from the seeder or from
// the web seed alone, a newer version costs only what is new, and nothing is written to the originals.
func TestTorrent(t *testing.T) {
	tx, cfg, ctx := testTx(t), testConfig(t), context.Background()
	big := func(b byte, n int) []byte { return bytes.Repeat([]byte{b, 1, 2, 3, 5}, n/5) }
	audio := map[string][]byte{}
	for i, a := range [][]byte{big(7, 3_000_000), big(8, 200_000), big(9, 1<<20)} {
		audio[addTake(t, tx, cfg, 910+i, a)] = a
	}
	gone := addTake(t, tx, cfg, 920, nil)

	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, path, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/api/data/files/"), "/")
		v, err := ReadVersion(cfg.Dir, id)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, v.Sources(cfg)[path])
	}))
	defer web.Close()
	cfg.PublicURL = web.URL

	s, err := newSeeder(cfg, quiet)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { s.close() }()
	dump, err := makeDump(ctx, tx, cfg, mustTakes(t, tx, cfg).files)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.update(ctx, tx, dump, mustTakes(t, tx, cfg)); err != nil {
		t.Fatal(err)
	}
	st := s.stats()
	if len(st) != 1 || st[0].Takes != 3 || len(st[0].Missing) != 1 || st[0].Missing[0] != gone {
		t.Fatalf("stats: %+v", st)
	}
	if err := s.update(ctx, tx, dump, mustTakes(t, tx, cfg)); err != nil || len(s.stats()) != 1 {
		t.Fatalf("the same takes made another torrent (%v)", err)
	}
	waitSeeding(t, s, st[0].Version)

	peer := client(t, 27200)
	first := download(t, peer, cfg, s.stats()[0], false)
	check(t, peer.dir, audio)
	_ = peer.ses.RemoveTorrent(first.ID(), true)

	// A new take, sorted before the others' end: the update downloads it, the README and the dump.
	extra := big(4, 2_000_000)
	audio[addTake(t, tx, cfg, 9100, extra)] = extra
	if err := s.update(ctx, tx, dump, mustTakes(t, tx, cfg)); err != nil {
		t.Fatal(err)
	}
	st = s.stats()
	if len(st) != 2 || st[0].Takes != 4 || st[1].Replaced == nil {
		t.Fatalf("after an update: %+v", st)
	}
	waitSeeding(t, s, st[0].Version)
	second := download(t, peer, cfg, st[0], false)
	check(t, peer.dir, audio)
	// README.txt changed; everything else that was there is reused. Padding counts as
	// downloaded, and a block may come twice (peer and web seed): one piece more for that.
	if got, most := second.Stats().Bytes.Downloaded, int64(len(extra)+2*pieceLen); got > most {
		t.Errorf("the update downloaded %d bytes, expected at most %d", got, most)
	}

	// From the web seed alone.
	other := client(t, 27300)
	download(t, other, cfg, st[0], true)
	check(t, other.dir, audio)

	// After a restart the same torrents are seeded again.
	s.close()
	if s, err = newSeeder(cfg, quiet); err != nil {
		t.Fatal(err)
	}
	waitSeeding(t, s, st[0].Version)
	waitSeeding(t, s, st[1].Version)

	// A replaced torrent is dropped after a week.
	old := s.versions[1]
	week := time.Now().Add(-keepReplaced - time.Hour)
	old.Replaced = &week
	if err := s.update(ctx, tx, dump, mustTakes(t, tx, cfg)); err != nil {
		t.Fatal(err)
	}
	if len(s.stats()) != 1 {
		t.Error("the old torrent is still there")
	}
	if _, err := os.Stat(versionDir(cfg.Dir, old.ID)); !os.IsNotExist(err) {
		t.Error("the old torrent's folder is still there")
	}
	for path, a := range audio {
		b, err := os.ReadFile(s.versions[0].Sources(cfg)[torrentName+"/"+path])
		if err != nil || !bytes.Equal(a, b) {
			t.Errorf("%s changed in the originals folder (%v)", path, err)
		}
	}
}

func waitSeeding(t *testing.T, s *seeder, version string) {
	t.Helper()
	for range 200 {
		tor := s.ses.GetTorrent(version)
		if tor != nil && tor.Stats().Status == torrent.Seeding {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("%s is not seeded: %+v", version, s.stats())
}

type peer struct {
	ses *torrent.Session
	dir string
}

func client(t *testing.T, port uint16) peer {
	t.Helper()
	c := torrent.DefaultConfig
	dir := t.TempDir()
	c.Database, c.DataDir, c.DataDirIncludesTorrentID = filepath.Join(dir, "s.db"), dir, false
	c.Host, c.PortBegin, c.PortEnd = "127.0.0.1", port, port+8
	c.DHTEnabled, c.PEXEnabled, c.RPCEnabled = false, false, false
	c.MaxOpenFiles = 2048 // rain lowers the process's limit to this; it cannot go up again
	ses, err := torrent.NewSession(c)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ses.Close() })
	return peer{ses, dir}
}

func download(t *testing.T, p peer, cfg Config, from Torrent, webOnly bool) *torrent.Torrent {
	t.Helper()
	f, err := os.Open(TorrentFile(cfg.Dir, from.Version))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	tor, err := p.ses.AddTorrent(f, nil)
	if err != nil {
		t.Fatal(err)
	}
	if tor.InfoHash().String() != from.InfoHash {
		t.Errorf("info hash %s, reported %s", tor.InfoHash(), from.InfoHash)
	}
	if !webOnly {
		_ = tor.AddPeer(fmt.Sprintf("127.0.0.1:%d", from.Port))
	}
	select {
	case <-tor.NotifyComplete():
	case <-time.After(30 * time.Second):
		t.Fatalf("not downloaded: %+v", tor.Stats())
	}
	return tor
}

func check(t *testing.T, dir string, audio map[string][]byte) {
	t.Helper()
	for path, a := range audio {
		b, err := os.ReadFile(filepath.Join(dir, torrentName, path))
		if err != nil || !bytes.Equal(a, b) {
			t.Errorf("%s: not the same after the download (%v)", path, err)
		}
	}
}

// TestOriginals: the originals go in; a few takes without one go in as listening
// copies, but a torrent of mostly copies, or of a file that changed, is refused.
func TestOriginals(t *testing.T) {
	tx, cfg, ctx := testTx(t), testConfig(t), context.Background()
	s := &seeder{cfg: cfg, log: quiet}
	addTake(t, tx, cfg, 1, nil)
	writeTest(t, filepath.Join(cfg.MediaDir, "audio/1.m4a"), []byte("copy"))
	set := mustTakes(t, tx, cfg)
	if len(set.items) != 1 || len(set.copies) != 1 || !strings.HasSuffix(set.items[0].Path, "-t1.listening-copy.m4a") {
		t.Fatalf("%+v", set)
	}
	if err := s.update(ctx, tx, nil, set); err == nil || !strings.Contains(err.Error(), "no original") {
		t.Errorf("a torrent of listening copies: %v", err)
	}
	path := addTake(t, tx, cfg, 2, []byte("original"))
	set = mustTakes(t, tx, cfg)
	i := slices.IndexFunc(set.items, func(it Item) bool { return it.Path == path })
	if i < 0 || set.items[i].Original == "" || set.items[i].Key != "" {
		t.Fatalf("%+v", set.items)
	}
	src := func(it Item) string { return (&Version{}).source(cfg, it) }
	if _, err := hashFiles(ctx, set.items, src); err != nil {
		t.Error(err)
	}
	set.items[i].SHA256 = strings.Repeat("0", 64)
	if _, err := hashFiles(ctx, set.items, src); err == nil {
		t.Error("a changed original was accepted")
	}
}

func TestVersionNames(t *testing.T) {
	for id, ok := range map[string]bool{"2026-12-24": true, "2026-12-24.2": true, "2026-12-24.1": false, "2026-12-24x2": false,
		"../../etc/pw": false, "2026-13-01": false, "2026-12-24/..": false, "": false} {
		if ValidVersion(id) != ok {
			t.Errorf("ValidVersion(%q) = %v", id, !ok)
		}
	}
}

func TestSlots(t *testing.T) {
	at := time.Date(2026, 12, 24, 3, 0, 0, 0, time.UTC)
	if got := nextSlot(at); !got.Equal(time.Date(2026, 12, 24, 4, 30, 0, 0, time.UTC)) {
		t.Errorf("next run %v", got)
	}
	if got := lastSlot(at.Add(3 * time.Hour)); !got.Equal(time.Date(2026, 12, 24, 4, 30, 0, 0, time.UTC)) {
		t.Errorf("last run %v", got)
	}
}
