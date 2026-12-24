package server

// The open data as files (package exports): the daily database dump and the
// torrent of every take. A process of its own makes and seeds them; this serves
// what it left in ExportsDir, and shows admins how it is doing (System page).

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/music-intelligence/music-intelligence/api/internal/exports"
)

// PublicCatalog filters a catalog entry to what everyone may see; false if the whole kind is for admins.
func PublicCatalog(kind string, doc []byte) ([]byte, bool) {
	if (kind == "dataset" && !datasetsPublic) || (kind == "paper" && !papersPublic) {
		return nil, false
	}
	if !datasetsPublic {
		doc = withoutHidden(kind, doc)
	}
	return doc, doc != nil
}

// exportsInfo is what everyone sees (GET /api/data/exports).
type exportsInfo struct {
	Dump    *exports.Dump   `json:"dump"`
	Torrent *exportsTorrent `json:"torrent"`
}

type exportsTorrent struct {
	Version  string    `json:"version"`
	At       time.Time `json:"at"`
	Takes    int       `json:"takes"`
	Bytes    int64     `json:"bytes"`
	InfoHash string    `json:"infoHash"`
	Magnet   string    `json:"magnet"`
}

func (s *Server) dataExports(w http.ResponseWriter, r *http.Request) {
	var out exportsInfo
	if st := exports.ReadStatus(s.cfg.ExportsDir); st != nil {
		out.Dump = st.Dump
		if t := currentTorrent(st); t != nil {
			out.Torrent = &exportsTorrent{t.Version, t.At, t.Takes, t.Bytes, t.InfoHash, t.Magnet}
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func currentTorrent(st *exports.Status) *exports.Torrent {
	if st == nil || len(st.Torrents) == 0 {
		return nil
	}
	return &st.Torrents[0]
}

// GET /api/data/music-intelligence.sqlite.gz and …/music-intelligence.csv.zip: the newest dump, under its dated name.
func (s *Server) dataDump(pick func(*exports.Dump) exports.File, contentType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		st := exports.ReadStatus(s.cfg.ExportsDir)
		if st == nil || st.Dump == nil {
			writeErr(w, http.StatusNotFound, "not_found", "There is no dump yet.")
			return
		}
		f := pick(st.Dump)
		s.serveExport(w, r, filepath.Join(s.cfg.ExportsDir, "dump", f.Name), f.Name, contentType, "public, max-age=300", nil)
	}
}

// GET /api/data/takes.torrent: the newest torrent.
func (s *Server) dataTorrent(w http.ResponseWriter, r *http.Request) {
	t := currentTorrent(exports.ReadStatus(s.cfg.ExportsDir))
	if t == nil {
		writeErr(w, http.StatusNotFound, "not_found", "There is no torrent yet.")
		return
	}
	s.serveTorrent(w, r, t.Version, "public, max-age=300")
}

// GET /api/data/torrents/{version}: one version's torrent, as the feed links it.
func (s *Server) dataTorrentVersion(w http.ResponseWriter, r *http.Request) {
	v, ok := strings.CutSuffix(r.PathValue("version"), ".torrent")
	if !ok || !exports.ValidVersion(v) {
		writeErr(w, http.StatusNotFound, "not_found", "No such torrent.")
		return
	}
	s.serveTorrent(w, r, v, "public, max-age=86400")
}

func (s *Server) serveTorrent(w http.ResponseWriter, r *http.Request, version, cache string) {
	s.serveExport(w, r, exports.TorrentFile(s.cfg.ExportsDir, version), "music-intelligence-takes-"+version+".torrent", "application/x-bittorrent", cache, nil)
}

func (s *Server) serveExport(w http.ResponseWriter, r *http.Request, path, name, contentType, cache string, speed *throttle) {
	f, err := os.Open(path)
	if err != nil {
		writeErr(w, http.StatusNotFound, "not_found", "No such file.")
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.IsDir() {
		writeErr(w, http.StatusNotFound, "not_found", "No such file.")
		return
	}
	h := w.Header()
	h.Set("Content-Type", contentType)
	h.Set("Cache-Control", cache)
	if name != "" {
		h.Set("Content-Disposition", `attachment; filename="`+name+`"`)
	}
	http.ServeContent(w, r, "", st.ModTime(), speed.file(r.Context(), f))
}

// webSeeds keeps the file list of the versions asked for lately: a client asks once per piece.
type webSeeds struct {
	mu sync.Mutex
	m  map[string]map[string]string
}

// GET /api/data/files/{version}/{path...}: the torrent's web seed (BEP 19).
// Its downloads share one speed, so that peers carry most of a torrent and the site stays quick.
func (s *Server) dataFile(w http.ResponseWriter, r *http.Request) {
	version := r.PathValue("version")
	s.seeds.mu.Lock()
	files := s.seeds.m[version]
	if files == nil {
		if v, err := exports.ReadVersion(s.cfg.ExportsDir, version); err == nil {
			files = v.Sources(exports.Config{Dir: s.cfg.ExportsDir, MediaDir: s.cfg.MediaDir, OriginalsDir: s.cfg.OriginalsDir})
			if len(s.seeds.m) >= exports.TorrentPorts || s.seeds.m == nil {
				s.seeds.m = map[string]map[string]string{}
			}
			s.seeds.m[version] = files
		}
	}
	s.seeds.mu.Unlock()
	path := files[r.PathValue("path")]
	if path == "" {
		writeErr(w, http.StatusNotFound, "not_found", "No such file.")
		return
	}
	ct := mediaTypes[strings.ToLower(filepath.Ext(path))]
	if ct == "" {
		ct = "application/octet-stream"
	}
	s.serveExport(w, r, path, "", ct, "public, max-age=86400", s.seedSpeed)
}

// GET /api/data/takes.rss: the torrents as a feed, for clients that add new ones by themselves.
func (s *Server) dataTorrentFeed(w http.ResponseWriter, r *http.Request) {
	type enclosure struct {
		URL    string `xml:"url,attr"`
		Length int64  `xml:"length,attr"`
		Type   string `xml:"type,attr"`
	}
	type guid struct {
		Perma bool   `xml:"isPermaLink,attr"`
		ID    string `xml:",chardata"`
	}
	type item struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		GUID        guid      `xml:"guid"`
		PubDate     string    `xml:"pubDate"`
		Enclosure   enclosure `xml:"enclosure"`
	}
	type channel struct {
		Title       string `xml:"title"`
		Link        string `xml:"link"`
		Description string `xml:"description"`
		Items       []item `xml:"item"`
	}
	base := s.publicURL()
	feed := struct {
		XMLName xml.Name `xml:"rss"`
		Version string   `xml:"version,attr"`
		Channel channel  `xml:"channel"`
	}{Version: "2.0", Channel: channel{Title: "Music Intelligence: every take", Link: base + "/data",
		Description: "A torrent of every take in the benchmark. A new one comes out when takes are added or changed."}}
	if st := exports.ReadStatus(s.cfg.ExportsDir); st != nil {
		for _, t := range st.Torrents {
			u := base + "/api/data/torrents/" + t.Version + ".torrent"
			var size int64
			if fi, err := os.Stat(exports.TorrentFile(s.cfg.ExportsDir, t.Version)); err == nil {
				size = fi.Size()
			}
			feed.Channel.Items = append(feed.Channel.Items, item{
				Title: "Every take, " + t.Version, Link: u, Description: fmt.Sprintf("%d takes, %.1f GB", t.Takes, float64(t.Bytes)/1e9),
				GUID: guid{ID: t.InfoHash}, PubDate: t.At.Format(time.RFC1123Z), Enclosure: enclosure{u, size, "application/x-bittorrent"},
			})
		}
	}
	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	_, _ = w.Write([]byte(xml.Header))
	_ = xml.NewEncoder(w).Encode(feed)
}

// adminExports is the System page's Public data panel.
type adminExports struct {
	Enabled bool            `json:"enabled"` // whether this API runs the worker
	Alive   bool            `json:"alive"`   // whether the worker reported lately
	Dir     string          `json:"dir"`
	Status  *exports.Status `json:"status"`
}

func (s *Server) exportsState() adminExports {
	st := exports.ReadStatus(s.cfg.ExportsDir)
	return adminExports{Enabled: s.cfg.Exports != nil, Alive: st != nil && time.Since(st.At) < time.Minute, Dir: s.cfg.ExportsDir, Status: st}
}

// POST /api/admin/exports/run: make the dump, and a torrent if the takes changed, now.
func (s *Server) adminRunExports(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Exports == nil {
		writeErr(w, http.StatusConflict, "exports_off", "Exports are off on this server (EXPORTS).")
		return
	}
	if err := s.cfg.Exports.RunNow(); err != nil {
		writeErr(w, http.StatusServiceUnavailable, "exports_down", "The exports process is not running. It is started again by itself.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
