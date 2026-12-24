// Package exports publishes the open data as files: a daily dump of the public
// part of the database, and a torrent of every take with the dump inside.
//
// It runs in a process of its own (`mib-api exports`), which the API starts and
// restarts (supervise.go), so hashing and seeding never slow the site down and a
// crash here never takes it with them. The two share only a folder: the worker
// writes files and status.json there, and the API serves them.
package exports

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	// The daily run, UTC: an hour after the database backup.
	runHour, runMinute = 4, 30
	statusEvery        = 15 * time.Second
	keepDumps          = 3
	// Replaced torrents are seeded this long, so downloads under way can finish.
	keepReplaced = 7 * 24 * time.Hour
	// TorrentPorts: one TCP port per seeded torrent, from Config.Port up; also the most torrents seeded at once.
	TorrentPorts = 8
)

// Torrent modes.
const (
	TorrentOn    = "on"
	TorrentLocal = "local" // seeded on this machine only: no trackers, no DHT (development)
	TorrentOff   = "off"
)

type Config struct {
	Dir      string // where the files go
	MediaDir string
	// OriginalsDir holds the files as the systems made them: <experiment>/<source_file>.
	OriginalsDir string
	DatabaseURL  string
	// PublicURL: the site's address, for the torrent's web seed; "" for none.
	PublicURL string
	Torrent   string
	Port      int
	Trackers  []string
	// UploadKBps caps what all torrents together upload.
	UploadKBps int64
	// Catalog filters a catalog entry to what is public; false leaves the entry out.
	Catalog func(kind string, doc []byte) ([]byte, bool)
}

// Status is what the worker last reported (status.json).
type Status struct {
	At      time.Time  `json:"at"` // when this was written: old means the worker is not running
	PID     int        `json:"pid"`
	Started time.Time  `json:"started"`
	Running bool       `json:"running"` // a run is under way
	LastRun *time.Time `json:"lastRun"`
	LastMs  int64      `json:"lastMs"`
	NextRun time.Time  `json:"nextRun"`
	// Error of the last run, "" if it went well.
	Error string `json:"error"`
	Dump  *Dump  `json:"dump"`
	Mode  string `json:"mode"` // on, local, off
	Port  int    `json:"port"`
	DHT   bool   `json:"dht"`
	// Torrents, newest first. The first is the current one.
	Torrents []Torrent `json:"torrents"`
}

// Dump is one day's database dump.
type Dump struct {
	At     time.Time  `json:"at"`
	SQLite File       `json:"sqlite"`
	CSV    File       `json:"csv"`
	Tables []TableRow `json:"tables"`
}

type File struct {
	Name   string `json:"name"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

type TableRow struct {
	Name string `json:"name"`
	Rows int    `json:"rows"`
}

// Torrent is one version of the torrent, with how it is doing.
type Torrent struct {
	Version  string    `json:"version"`
	At       time.Time `json:"at"`
	InfoHash string    `json:"infoHash"`
	Magnet   string    `json:"magnet"`
	Takes    int       `json:"takes"`
	Copies   []string  `json:"copies"`  // of these, takes in it as listening copies: their original is not here
	Missing  []string  `json:"missing"` // takes in the database with no audio here
	Files    int       `json:"files"`
	Bytes    int64     `json:"bytes"`
	// Replaced: when a newer version took its place.
	Replaced *time.Time `json:"replaced,omitempty"`

	State    string `json:"state"`
	Error    string `json:"error,omitempty"`
	Peers    int    `json:"peers"`
	Uploaded int64  `json:"uploaded"`
	Port     int    `json:"port"`
}

// ReadStatus reads the worker's last report; nil when there is none.
func ReadStatus(dir string) *Status {
	b, err := os.ReadFile(filepath.Join(dir, "status.json"))
	if err != nil {
		return nil
	}
	var st Status
	if json.Unmarshal(b, &st) != nil {
		return nil
	}
	return &st
}

type worker struct {
	cfg  Config
	log  *slog.Logger
	st   Status
	seed *seeder
}

// Run is the worker: it makes the exports once a day, seeds the torrents and
// reports, until ctx ends. A line on commands asks for a run now.
func Run(ctx context.Context, cfg Config, commands io.Reader, log *slog.Logger) error {
	if err := os.MkdirAll(cfg.Dir, 0o755); err != nil {
		return err
	}
	// One worker per folder.
	lock, err := os.OpenFile(filepath.Join(cfg.Dir, ".lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fmt.Errorf("another exports worker uses %s", cfg.Dir)
	}

	w := &worker{cfg: cfg, log: log}
	if old := ReadStatus(cfg.Dir); old != nil {
		w.st = *old
	}
	w.st.PID, w.st.Started, w.st.Running = os.Getpid(), time.Now().UTC(), false
	w.st.Mode, w.st.Port, w.st.DHT = cfg.Torrent, cfg.Port, cfg.Torrent == TorrentOn

	if cfg.Torrent != TorrentOff {
		if w.seed, err = newSeeder(cfg, log); err != nil {
			return fmt.Errorf("torrent: %w", err)
		}
		defer w.seed.close()
	}

	ask := make(chan struct{}, 1)
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	go func() {
		buf := make([]byte, 64)
		for {
			n, err := commands.Read(buf)
			if n > 0 {
				select {
				case ask <- struct{}{}:
				default:
				}
			}
			if err != nil { // the API is gone: so are we
				stop()
				return
			}
		}
	}()

	due := w.st.LastRun == nil || w.st.LastRun.Before(lastSlot(time.Now())) || w.st.Error != ""
	w.report()
	tick := time.NewTicker(statusEvery)
	defer tick.Stop()
	done := make(chan runResult, 1)
	for {
		if !w.st.Running && (due || !time.Now().Before(w.st.NextRun)) {
			due = false
			w.st.Running, w.st.NextRun = true, nextSlot(time.Now())
			w.report()
			go func() { done <- w.run(ctx) }()
		}
		select {
		case <-ctx.Done():
			if w.st.Running {
				<-done
				w.st.Running = false
			}
			w.report()
			return nil
		case <-ask:
			due = true
		case r := <-done:
			now := time.Now().UTC()
			w.st.Running, w.st.LastRun, w.st.LastMs, w.st.Error = false, &now, r.took.Milliseconds(), ""
			if r.dump != nil {
				w.st.Dump = r.dump
			}
			if r.err != nil {
				w.st.Error = r.err.Error()
				log.Error("exports failed", "err", r.err)
				// Again in an hour, unless the daily run comes first.
				if retry := now.Add(time.Hour); retry.Before(w.st.NextRun) {
					w.st.NextRun = retry
				}
			} else {
				log.Info("exports done", "ms", w.st.LastMs)
			}
			w.report()
		case <-tick.C:
			w.report()
		}
	}
}

func lastSlot(t time.Time) time.Time {
	t = t.UTC()
	s := time.Date(t.Year(), t.Month(), t.Day(), runHour, runMinute, 0, 0, time.UTC)
	if s.After(t) {
		s = s.AddDate(0, 0, -1)
	}
	return s
}

func nextSlot(t time.Time) time.Time { return lastSlot(t).AddDate(0, 0, 1) }

type runResult struct {
	dump *Dump
	took time.Duration
	err  error
}

// run makes today's dump, then a new torrent if the takes changed.
func (w *worker) run(ctx context.Context) (r runResult) {
	start := time.Now()
	defer func() { r.took = time.Since(start) }()
	db, err := pgx.Connect(ctx, w.cfg.DatabaseURL)
	if err != nil {
		r.err = err
		return
	}
	defer db.Close(context.Background())
	// One snapshot for everything, so the tables agree with each other and with the torrent.
	tx, err := db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		r.err = err
		return
	}
	defer tx.Rollback(context.Background())
	takes, err := listTakes(ctx, tx, w.cfg)
	if err != nil {
		r.err = err
		return
	}
	if r.dump, err = makeDump(ctx, tx, w.cfg, takes.files); err != nil {
		r.dump, r.err = nil, fmt.Errorf("database dump: %w", err)
		return
	}
	if w.seed != nil {
		if err := w.seed.update(ctx, tx, r.dump, takes); err != nil {
			r.err = fmt.Errorf("torrent: %w", err)
		}
	}
	return
}

func (w *worker) report() {
	w.st.At = time.Now().UTC()
	if w.seed != nil {
		w.st.Torrents = w.seed.stats()
	} else {
		w.st.Torrents = nil
	}
	if err := writeJSONFile(filepath.Join(w.cfg.Dir, "status.json"), w.st); err != nil {
		w.log.Warn("exports status not written", "err", err)
	}
}

func writeJSONFile(path string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return writeFile(path, b)
}

// writeFile replaces path in one step, so a reader never sees half a file.
func writeFile(path string, b []byte) error {
	tmp := path + ".part"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// prune removes all but the newest keep files of dir with this ending (names start with the time).
func prune(dir, suffix string, keep int) error {
	es, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var names []string
	for _, e := range es {
		if strings.HasPrefix(e.Name(), dumpPrefix) && strings.HasSuffix(e.Name(), suffix) {
			names = append(names, e.Name())
		}
	}
	slices.Sort(names)
	var errs []error
	for i := 0; i < len(names)-keep; i++ {
		errs = append(errs, os.Remove(filepath.Join(dir, names[i])))
	}
	return errors.Join(errs...)
}
