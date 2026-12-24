package exports

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/cenkalti/rain/v2/storage"
	"github.com/cenkalti/rain/v2/torrent"
	"github.com/jackc/pgx/v5"
)

// DefaultTrackers are public ones; DHT and peer exchange work beside them.
var DefaultTrackers = []string{
	"udp://tracker.opentrackr.org:1337/announce",
	"udp://open.stealth.si:80/announce",
	"udp://tracker.torrent.eu.org:451/announce",
}

// seeder seeds the current torrent and the ones it replaced lately.
type seeder struct {
	cfg Config
	log *slog.Logger
	ses *torrent.Session

	mu       sync.Mutex
	versions []*Version // newest first
}

func newSeeder(cfg Config, log *slog.Logger) (*seeder, error) {
	s := &seeder{cfg: cfg, log: log}
	var err error
	if s.versions, err = versions(cfg.Dir); err != nil {
		return nil, err
	}
	c := torrent.DefaultConfig
	c.Database = filepath.Join(cfg.Dir, "rain", "session.db")
	c.DataDir = filepath.Join(cfg.Dir, "rain")
	// Never the default storage: it opens files for writing, and may resize or refill them.
	c.CustomStorage = readOnly{cfg}
	c.RPCEnabled = false
	c.PortBegin, c.PortEnd = uint16(cfg.Port), uint16(cfg.Port+TorrentPorts)
	c.DHTPort = uint16(cfg.Port)
	c.MaxOpenFiles = 2048
	c.ReadCacheSize, c.WriteCacheSize = 64<<20, 16<<20
	c.SpeedLimitUpload = cfg.UploadKBps
	c.UnchokedPeers, c.MaxPeerAccept = 8, 60
	c.TrackerStopTimeout = time.Second // a deploy waits for this process to end
	if cfg.Torrent != TorrentOn {
		c.Host, c.DHTEnabled, c.PEXEnabled = "127.0.0.1", false, false
	}
	if s.ses, err = torrent.NewSession(c); err != nil {
		return nil, err
	}
	// Torrents of removed versions cannot be loaded: forget them.
	if err := s.ses.CleanDatabase(); err != nil {
		log.Warn("torrent session not cleaned", "err", err)
	}
	for _, v := range s.versions {
		if err := s.add(v); err != nil {
			log.Error("torrent not seeded", "version", v.ID, "err", err)
		}
	}
	return s, nil
}

func (s *seeder) close() { _ = s.ses.Close() }

// add starts seeding a version, or starts it again if it had stopped.
func (s *seeder) add(v *Version) error {
	if t := s.ses.GetTorrent(v.ID); t != nil {
		if t.Stats().Status == torrent.Stopped {
			return t.Start()
		}
		return nil
	}
	b, err := os.ReadFile(TorrentFile(s.cfg.Dir, v.ID))
	if err != nil {
		return err
	}
	_, err = s.ses.AddTorrent(bytes.NewReader(b), &torrent.AddTorrentOptions{ID: v.ID})
	return err
}

// update builds and seeds a new torrent if the takes changed, and drops old ones.
func (s *seeder) update(ctx context.Context, tx pgx.Tx, dump *Dump, takes *takeSet) error {
	s.mu.Lock()
	cur := append([]*Version(nil), s.versions...)
	s.mu.Unlock()
	if n := len(takes.items); n == 0 {
		return errors.New("no take has its audio here")
	} else if without := len(takes.copies); float64(without) > maxWithout*float64(n) {
		return fmt.Errorf("%d of %d takes have no original in %s: upload them with `mib remote originals`", without, n, s.cfg.OriginalsDir)
	}
	if len(cur) == 0 || cur[0].Digest != takes.digest {
		v, err := build(ctx, tx, s.cfg, dump, takes)
		if err != nil {
			return err
		}
		s.log.Info("torrent built", "version", v.ID, "takes", v.Takes, "copies", len(v.Copies), "missing", len(v.Missing), "infohash", v.InfoHash)
		if len(cur) > 0 {
			old := *cur[0]
			old.Replaced = &v.At
			if err := old.save(s.cfg.Dir); err != nil {
				return err
			}
			cur[0] = &old
		}
		cur = append([]*Version{v}, cur...)
	}
	keep := cur[:0:0]
	for i, v := range cur {
		if i > 0 && (i >= TorrentPorts-1 || v.Replaced == nil || time.Since(*v.Replaced) > keepReplaced) {
			// The storage has nothing to delete: this only stops seeding.
			if err := s.ses.RemoveTorrent(v.ID, true); err != nil {
				return err
			}
			if err := os.RemoveAll(versionDir(s.cfg.Dir, v.ID)); err != nil {
				return err
			}
			continue
		}
		keep = append(keep, v)
	}
	s.mu.Lock()
	s.versions = keep
	s.mu.Unlock()
	var errs []error
	for _, v := range keep {
		if err := s.add(v); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", v.ID, err))
		}
	}
	return errors.Join(errs...)
}

func (s *seeder) stats() []Torrent {
	s.mu.Lock()
	vs := append([]*Version(nil), s.versions...)
	s.mu.Unlock()
	out := []Torrent{}
	for _, v := range vs {
		t := Torrent{Version: v.ID, At: v.At, InfoHash: v.InfoHash, Magnet: v.magnet(s.cfg), Takes: v.Takes, Copies: v.Copies, Missing: v.Missing,
			Files: len(v.Items), Bytes: v.Bytes, Replaced: v.Replaced, State: "Not started"}
		if t.Missing == nil {
			t.Missing = []string{}
		}
		if t.Copies == nil {
			t.Copies = []string{}
		}
		if rt := s.ses.GetTorrent(v.ID); rt != nil {
			st := rt.Stats()
			t.State, t.Peers, t.Uploaded, t.Port = st.Status.String(), st.Peers.Total, st.Bytes.Uploaded, st.Port
			if st.Error != nil {
				t.Error = st.Error.Error()
			}
		}
		out = append(out, t)
	}
	return out
}

// readOnly is the torrent client's view of the audio folders: it can read the
// files of a version and nothing else, and can never write.
type readOnly struct{ cfg Config }

func (p readOnly) GetStorage(id string) (storage.Storage, error) {
	v, err := ReadVersion(p.cfg.Dir, id)
	if err != nil {
		return nil, err
	}
	return &versionStorage{v.Sources(p.cfg)}, nil
}

type versionStorage struct{ files map[string]string }

func (s *versionStorage) RootDir() string { return torrentName }

func (s *versionStorage) Open(name string, size int64) (storage.File, bool, error) {
	path, ok := s.files[filepath.ToSlash(name)]
	if !ok {
		return nil, false, fmt.Errorf("not in this torrent: %s", name)
	}
	st, err := os.Stat(path)
	if err != nil {
		return nil, false, err
	}
	if st.Size() != size {
		return nil, false, fmt.Errorf("%s changed size", name)
	}
	return readOnlyFile(path), true, nil
}

// readOnlyFile opens its file for each read: thousands of takes need not stay open.
type readOnlyFile string

func (f readOnlyFile) ReadAt(b []byte, off int64) (int, error) {
	h, err := os.Open(string(f))
	if err != nil {
		return 0, err
	}
	defer h.Close()
	return h.ReadAt(b, off)
}

func (readOnlyFile) WriteAt([]byte, int64) (int, error) {
	return 0, errors.New("audio is read-only for torrents")
}

func (readOnlyFile) Close() error { return nil }
