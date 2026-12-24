package exports

import (
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/zeebo/bencode"
)

// torrentName is the folder a download makes. It never changes, so a newer
// torrent added over an older download reuses every file already there.
const torrentName = "music-intelligence-takes"

// pieceLen: every file starts on a piece (BEP 47 padding), so adding or changing
// a take changes no other file's pieces.
const pieceLen = 2 << 20

// takePath is a take's path in the torrent without its ending, from outputs' columns.
const takePath = `experiment_id || '/' || replace(system_id, '/', '__') || '/' || brief_id || '-t' || take`

// maxWithout: the share of takes that may go in as listening copies because their
// original is not on this machine. Beyond it the originals have not been uploaded,
// and a torrent of listening copies is not what this publishes.
const maxWithout = 0.1

// Item is one file of a torrent: a take's original (Original, in the originals
// folder), its listening copy (Key, in the media folder) where there is no
// original, or a file of the version's own folder.
type Item struct {
	Path     string `json:"path"`
	Original string `json:"original,omitempty"`
	Key      string `json:"key,omitempty"`
	Size     int64  `json:"size"`
	// SHA256 the original must have, as recorded at import.
	SHA256 string `json:"sha256,omitempty"`
}

// takeSet is every take in the database and the file each goes into the torrent as.
type takeSet struct {
	items   []Item
	files   map[string]string // output id → path in the torrent
	copies  []string          // takes that go in as listening copies
	missing []string          // takes with no audio here at all
	digest  string
}

// Version is one built torrent: torrents/<id>/version.json.
type Version struct {
	ID       string     `json:"id"`
	At       time.Time  `json:"at"`
	InfoHash string     `json:"infoHash"`
	Takes    int        `json:"takes"`
	Copies   []string   `json:"copies"` // of the takes, those in it as listening copies
	Missing  []string   `json:"missing"`
	Bytes    int64      `json:"bytes"`
	Digest   string     `json:"digest"` // of the takes: the same digest needs no new torrent
	Replaced *time.Time `json:"replaced,omitempty"`
	Items    []Item     `json:"items"`
}

func versionDir(dir, id string) string { return filepath.Join(dir, "torrents", id) }

// TorrentFile is where a version's .torrent is.
func TorrentFile(dir, id string) string {
	return filepath.Join(versionDir(dir, id), "takes.torrent")
}

// ValidVersion: whether id can be a version's name (a day, perhaps with a number).
func ValidVersion(id string) bool {
	if len(id) < 10 || len(id) > 16 {
		return false
	}
	if _, err := time.Parse("2006-01-02", id[:10]); err != nil {
		return false
	}
	if id[10:] == "" {
		return true
	}
	n, err := strconv.Atoi(strings.TrimPrefix(id[10:], "."))
	return err == nil && n > 1 && id[10] == '.'
}

// ReadVersion reads one version.
func ReadVersion(dir, id string) (*Version, error) {
	if !ValidVersion(id) {
		return nil, os.ErrNotExist
	}
	b, err := os.ReadFile(filepath.Join(versionDir(dir, id), "version.json"))
	if err != nil {
		return nil, err
	}
	var v Version
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// source is the file on disk behind an item.
func (v *Version) source(cfg Config, it Item) string {
	switch {
	case it.Original != "":
		return filepath.Join(cfg.OriginalsDir, filepath.FromSlash(it.Original))
	case it.Key != "":
		return filepath.Join(cfg.MediaDir, filepath.FromSlash(it.Key))
	}
	return filepath.Join(versionDir(cfg.Dir, v.ID), "files", it.Path)
}

// Sources maps every path a client may ask the web seed for ("<torrent name>/<path>") to its file.
func (v *Version) Sources(cfg Config) map[string]string {
	m := make(map[string]string, len(v.Items))
	for _, it := range v.Items {
		m[torrentName+"/"+it.Path] = v.source(cfg, it)
	}
	return m
}

func (v *Version) magnet(cfg Config) string {
	m := "magnet:?xt=urn:btih:" + v.InfoHash + "&dn=" + url.QueryEscape(torrentName)
	if cfg.Torrent == TorrentOn {
		for _, t := range cfg.Trackers {
			m += "&tr=" + url.QueryEscape(t)
		}
	}
	if ws := webSeed(cfg, v.ID); ws != "" {
		m += "&ws=" + url.QueryEscape(ws)
	}
	return m
}

// webSeed is the address clients download from over HTTP (BEP 19): they add the torrent's name and the file's path.
func webSeed(cfg Config, id string) string {
	if cfg.PublicURL == "" {
		return ""
	}
	return strings.TrimRight(cfg.PublicURL, "/") + "/api/data/files/" + id + "/"
}

// versions lists the built torrents, newest first.
func versions(dir string) ([]*Version, error) {
	es, err := os.ReadDir(filepath.Join(dir, "torrents"))
	if os.IsNotExist(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var out []*Version
	for _, e := range es {
		// A folder without a readable version.json is a build that was cut short.
		if v, err := ReadVersion(dir, e.Name()); err == nil && v.ID == e.Name() {
			out = append(out, v)
		}
	}
	slices.SortFunc(out, func(a, b *Version) int {
		if c := b.At.Compare(a.At); c != 0 {
			return c
		}
		return strings.Compare(b.ID, a.ID)
	})
	return out, nil
}

// listTakes finds the file of every take in the database, whatever its experiment's status.
func listTakes(ctx context.Context, tx pgx.Tx, cfg Config) (*takeSet, error) {
	rows, err := tx.Query(ctx, `SELECT id::text, `+takePath+`, experiment_id || '/' || coalesce(meta->>'source_file', ''), source_sha256, audio_key FROM outputs`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	size := func(dir, name string) (int64, bool) {
		if dir == "" || !filepath.IsLocal(filepath.FromSlash(name)) {
			return 0, false
		}
		st, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil || !st.Mode().IsRegular() {
			return 0, false
		}
		return st.Size(), true
	}
	t := &takeSet{files: map[string]string{}}
	for rows.Next() {
		var id, path, original, sha, key string
		if err := rows.Scan(&id, &path, &original, &sha, &key); err != nil {
			return nil, err
		}
		it := Item{}
		if n, ok := size(cfg.OriginalsDir, original); ok {
			it = Item{Path: path + strings.ToLower(filepath.Ext(original)), Original: original, Size: n, SHA256: sha}
		} else if n, ok := size(cfg.MediaDir, key); ok {
			it = Item{Path: path + ".listening-copy" + strings.ToLower(filepath.Ext(key)), Key: key, Size: n}
			t.copies = append(t.copies, path)
		} else {
			t.missing = append(t.missing, path)
			continue
		}
		t.files[id] = it.Path
		t.items = append(t.items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	slices.Sort(t.copies)
	slices.Sort(t.missing)
	slices.SortFunc(t.items, func(a, b Item) int { return strings.Compare(a.Path, b.Path) })
	h := sha256.New()
	for _, it := range t.items {
		fmt.Fprintf(h, "%s|%s|%s|%d\n", it.Path, it.SHA256, it.Key, it.Size)
	}
	t.digest = hex.EncodeToString(h.Sum(nil))
	return t, nil
}

type bFile struct {
	Attr   string   `bencode:"attr,omitempty"`
	Length int64    `bencode:"length"`
	Path   []string `bencode:"path"`
}

type bInfo struct {
	Files       []bFile `bencode:"files"`
	Name        string  `bencode:"name"`
	PieceLength int64   `bencode:"piece length"`
	Pieces      []byte  `bencode:"pieces"`
}

// hashFiles builds a torrent's info: the files, each padded to a whole piece, and their hashes.
func hashFiles(ctx context.Context, items []Item, source func(Item) string) (bInfo, error) {
	info := bInfo{Name: torrentName, PieceLength: pieceLen}
	buf := make([]byte, pieceLen)
	for i, it := range items {
		if err := ctx.Err(); err != nil {
			return info, err
		}
		f, err := os.Open(source(it))
		if err != nil {
			return info, err
		}
		info.Files = append(info.Files, bFile{Length: it.Size, Path: strings.Split(it.Path, "/")})
		last := i == len(items)-1
		whole := sha256.New()
		for left := it.Size; left > 0; {
			n := min(left, pieceLen)
			if _, err := io.ReadFull(f, buf[:n]); err != nil {
				f.Close()
				return info, fmt.Errorf("%s: %w", it.Path, err)
			}
			if it.SHA256 != "" {
				whole.Write(buf[:n])
			}
			left -= n
			end := n
			if n < pieceLen && !last { // pad with zeros up to the next piece
				clear(buf[n:])
				end = pieceLen
				info.Files = append(info.Files, bFile{Attr: "p", Length: pieceLen - n, Path: []string{".pad", strconv.FormatInt(pieceLen-n, 10)}})
			}
			sum := sha1.Sum(buf[:end])
			info.Pieces = append(info.Pieces, sum[:]...)
		}
		f.Close()
		if it.SHA256 != "" && hex.EncodeToString(whole.Sum(nil)) != it.SHA256 {
			return info, fmt.Errorf("%s is not the file that was imported (its SHA-256 differs)", it.Original)
		}
	}
	return info, nil
}

// build makes a new version of the torrent: the takes, the dump of the same moment and a README.
func build(ctx context.Context, tx pgx.Tx, cfg Config, dump *Dump, set *takeSet) (*Version, error) {
	now := time.Now().UTC().Truncate(time.Second)
	v := &Version{ID: now.Format("2006-01-02"), At: now, Takes: len(set.items), Copies: set.copies, Missing: set.missing, Digest: set.digest}
	for n := 2; ; n++ {
		if _, err := ReadVersion(cfg.Dir, v.ID); err != nil {
			break
		}
		v.ID = fmt.Sprintf("%s.%d", now.Format("2006-01-02"), n)
	}
	dir := versionDir(cfg.Dir, v.ID)
	if err := os.RemoveAll(dir); err != nil { // left from a build that was cut short
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(dir, "files"), 0o755); err != nil {
		return nil, err
	}
	readme, err := readmeText(ctx, tx, v)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, "files", "README.txt"), readme, 0o644); err != nil {
		return nil, err
	}
	const db = "music-intelligence.sqlite.gz"
	if err := copyFile(filepath.Join(cfg.Dir, "dump", dump.SQLite.Name), filepath.Join(dir, "files", db)); err != nil {
		return nil, err
	}
	v.Items = append([]Item{{Path: "README.txt", Size: int64(len(readme))}, {Path: db, Size: dump.SQLite.Bytes}}, set.items...)
	for _, it := range v.Items {
		v.Bytes += it.Size
	}
	info, err := hashFiles(ctx, v.Items, func(it Item) string { return v.source(cfg, it) })
	if err != nil {
		return nil, err
	}
	raw, err := bencode.EncodeBytes(info)
	if err != nil {
		return nil, err
	}
	sum := sha1.Sum(raw)
	v.InfoHash = hex.EncodeToString(sum[:])
	meta := map[string]any{"info": bencode.RawMessage(raw), "creation date": now.Unix(), "created by": "Music Intelligence",
		"comment": "Every take of Music Intelligence, " + v.ID + ". https://musicintelligence.xyz/data"}
	if cfg.Torrent == TorrentOn && len(cfg.Trackers) > 0 {
		meta["announce"] = cfg.Trackers[0]
		tiers := [][]string{}
		for _, t := range cfg.Trackers {
			tiers = append(tiers, []string{t})
		}
		meta["announce-list"] = tiers
	}
	if ws := webSeed(cfg, v.ID); ws != "" {
		meta["url-list"] = []string{ws}
	}
	b, err := bencode.EncodeBytes(meta)
	if err != nil {
		return nil, err
	}
	if err := writeFile(TorrentFile(cfg.Dir, v.ID), b); err != nil {
		return nil, err
	}
	// Last: with it the version counts as built.
	return v, v.save(cfg.Dir)
}

func (v *Version) save(dir string) error {
	return writeJSONFile(filepath.Join(versionDir(dir, v.ID), "version.json"), v)
}

func copyFile(from, to string) error {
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
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}

// readmeText says what is in the torrent, and whose terms each system's audio is under.
func readmeText(ctx context.Context, tx pgx.Tx, v *Version) ([]byte, error) {
	var b strings.Builder
	fmt.Fprintf(&b, `Music Intelligence: every take
==============================

%d takes, %s. From https://musicintelligence.xyz, an open benchmark of music AI.

  <experiment>/<system>/<brief>-t<take>.*     the takes: the original files, untouched, as
                                              each system gave them (FLAC, MP3 or M4A; a WAV
                                              was turned into FLAC, which loses nothing)
  ....listening-copy.m4a                      %d takes whose original we do not have here:
                                              the copy listeners hear, AAC at -16 LUFS
  music-intelligence.sqlite.gz                the public database of the same day: briefs,
                                              systems, takes, rankings and the directory
                                              (takes.file is the path of each take here)

A newer torrent comes out when takes are added or changed:
https://musicintelligence.xyz/data. Add it over this folder and your client
downloads only what is new.

Licences
--------

The database is under CC BY 4.0. Credit: Music Intelligence
(musicintelligence.xyz), CC BY 4.0.

The audio is not: Music Intelligence does not relicense it. The terms of the
system that made a take apply to it. Read them before you reuse the audio or
train on it.

`, v.Takes, v.At.Format("2 January 2006"), len(v.Copies))
	rows, err := tx.Query(ctx, `SELECT s.id, s.name, count(*), coalesce(s.meta->>'licence', ''), coalesce(m.doc->'rights'->>'source', m.doc->'terms'->>'source', s.meta->>'url', '')
		FROM outputs o JOIN systems s ON s.id = o.system_id LEFT JOIN models m ON m.id = s.model_id GROUP BY s.id, m.id ORDER BY s.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, name, licence, link string
		var n int
		if err := rows.Scan(&id, &name, &n, &licence, &link); err != nil {
			return nil, err
		}
		fmt.Fprintf(&b, "%s (%s), %d takes\n", strings.ReplaceAll(id, "/", "__"), name, n)
		if licence != "" {
			fmt.Fprintf(&b, "  %s\n", licence)
		}
		if link != "" {
			fmt.Fprintf(&b, "  %s\n", link)
		}
	}
	return []byte(b.String()), rows.Err()
}
