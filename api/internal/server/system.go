package server

// The admin System page: how the API process, its host, the database, the job
// queue, requests and the chat are doing. A sampler takes a reading every
// sampleEvery and keeps the last hour, so the page can draw trends; the
// request counters are fed by logRequests. Host figures come from /proc and
// are left out where there is none (development on macOS).

import (
	"bufio"
	"context"
	"net/http"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	sampleEvery = 10 * time.Second
	sampleKeep  = 360 // one hour
)

var processStart = time.Now()

// sample: one reading, for the page's trend lines.
type sample struct {
	At         time.Time `json:"at"`
	CPU        float64   `json:"cpu"` // % of one core over the last interval
	RSS        int64     `json:"rss"` // bytes; the Go runtime's own figure without /proc
	Heap       uint64    `json:"heap"`
	Goroutines int       `json:"goroutines"`
	Requests   float64   `json:"rps"`
	P95        float64   `json:"p95"` // ms over the last interval
	Errors     int64     `json:"errors"`
	DBInUse    int32     `json:"dbInUse"`
	Sockets    int       `json:"sockets"`
}

type monitor struct {
	requests, status4xx, status5xx atomic.Int64

	// endpoints: per route pattern ("GET /api/families/{slug}"), since start.
	epMu      sync.Mutex
	endpoints map[string]*endpointStat

	mu      sync.Mutex
	window  []float64 // request durations (ms) since the last sample
	samples []sample
	lastCPU time.Duration
	lastAt  time.Time
	lastReq int64
	last5xx int64
}

func newMonitor() *monitor {
	return &monitor{lastAt: time.Now(), lastCPU: cpuTime(), endpoints: map[string]*endpointStat{}}
}

// endpointRecent: how many of an endpoint's latest durations are kept for its percentiles.
const endpointRecent = 500

type endpointStat struct {
	count, c4xx, c5xx int64
	totalMs, maxMs    float64
	last              time.Time
	recent            []float64 // a ring of the latest durations
	next              int
}

// patternKey: where the router leaves the matched route, for logRequests to read
// (middleware between them may hand the router a copy of the request).
type patternKey struct{}

// tapPattern copies the route the router matched into the request's context slot.
func tapPattern(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		if p, ok := r.Context().Value(patternKey{}).(*string); ok {
			*p = r.Pattern
		}
	})
}

// endpoint counts one request against its route.
func (m *monitor) endpoint(pattern string, status int, d time.Duration) {
	if pattern == "" {
		pattern = "(no route)"
	}
	ms := float64(d.Microseconds()) / 1000
	m.epMu.Lock()
	defer m.epMu.Unlock()
	e := m.endpoints[pattern]
	if e == nil {
		if len(m.endpoints) >= 400 { // patterns are finite; this only guards against surprises
			return
		}
		e = &endpointStat{}
		m.endpoints[pattern] = e
	}
	e.count++
	switch {
	case status >= 500:
		e.c5xx++
	case status >= 400:
		e.c4xx++
	}
	e.totalMs += ms
	e.maxMs = max(e.maxMs, ms)
	e.last = time.Now()
	if len(e.recent) < endpointRecent {
		e.recent = append(e.recent, ms)
	} else {
		e.recent[e.next] = ms
		e.next = (e.next + 1) % endpointRecent
	}
}

type endpointRow struct {
	Pattern string    `json:"pattern"`
	Count   int64     `json:"count"`
	C4xx    int64     `json:"4xx"`
	C5xx    int64     `json:"5xx"`
	AvgMs   float64   `json:"avgMs"`
	P50     float64   `json:"p50"`
	P95     float64   `json:"p95"`
	MaxMs   float64   `json:"maxMs"`
	TotalMs float64   `json:"totalMs"`
	Last    time.Time `json:"last"`
}

func (m *monitor) endpointRows() []endpointRow {
	m.epMu.Lock()
	defer m.epMu.Unlock()
	out := make([]endpointRow, 0, len(m.endpoints))
	for p, e := range m.endpoints {
		out = append(out, endpointRow{Pattern: p, Count: e.count, C4xx: e.c4xx, C5xx: e.c5xx, AvgMs: e.totalMs / float64(e.count),
			P50: percentile(e.recent, 0.5), P95: percentile(e.recent, 0.95), MaxMs: e.maxMs, TotalMs: e.totalMs, Last: e.last})
	}
	slices.SortFunc(out, func(a, b endpointRow) int { return cmpFloat(b.TotalMs, a.TotalMs) })
	return out
}

func cmpFloat(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// record counts one request (from logRequests).
func (m *monitor) record(status int, d time.Duration) {
	m.requests.Add(1)
	switch {
	case status >= 500:
		m.status5xx.Add(1)
	case status >= 400:
		m.status4xx.Add(1)
	}
	m.mu.Lock()
	if len(m.window) < 50_000 {
		m.window = append(m.window, float64(d.Microseconds())/1000)
	}
	m.mu.Unlock()
}

func cpuTime() time.Duration {
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		return 0
	}
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

func percentile(xs []float64, p float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	ys := slices.Clone(xs)
	slices.Sort(ys)
	return ys[min(len(ys)-1, int(float64(len(ys))*p))]
}

// procStatus reads a "Key: n kB" line from /proc/self/status, in bytes (0 without /proc).
func procStatus(key string) int64 {
	f, err := os.Open("/proc/self/status")
	if err != nil {
		return 0
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if k, v, ok := strings.Cut(sc.Text(), ":"); ok && k == key {
			n, _ := strconv.ParseInt(strings.Fields(v)[0], 10, 64)
			return n * 1024
		}
	}
	return 0
}

func (s *Server) takeSample() sample {
	m := s.mon
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	now := time.Now()
	cpu := cpuTime()
	req := m.requests.Load()
	e5 := m.status5xx.Load()
	m.mu.Lock()
	wall := now.Sub(m.lastAt).Seconds()
	x := sample{
		At:         now,
		Heap:       ms.HeapAlloc,
		Goroutines: runtime.NumGoroutine(),
		P95:        percentile(m.window, 0.95),
		Errors:     e5 - m.last5xx,
		DBInUse:    s.db.Stat().AcquiredConns(),
		Sockets:    s.chat.sockets(),
	}
	if wall > 0 {
		x.CPU = float64(cpu-m.lastCPU) / float64(time.Second) / wall * 100
		x.Requests = float64(req-m.lastReq) / wall
	}
	if x.RSS = procStatus("VmRSS"); x.RSS == 0 {
		x.RSS = int64(ms.Sys)
	}
	m.window = m.window[:0]
	m.lastAt, m.lastCPU, m.lastReq, m.last5xx = now, cpu, req, e5
	if m.samples = append(m.samples, x); len(m.samples) > sampleKeep {
		m.samples = m.samples[len(m.samples)-sampleKeep:]
	}
	m.mu.Unlock()
	return x
}

// sample runs until ctx ends.
func (s *Server) sampleLoop(ctx context.Context) {
	t := time.NewTicker(sampleEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.takeSample()
		}
	}
}

func (h *chatHub) sockets() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.clients)
}

type diskUse struct {
	Path  string `json:"path"`
	Total uint64 `json:"total"`
	Free  uint64 `json:"free"`
}

func disk(path string) *diskUse {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return nil
	}
	bs := uint64(st.Bsize)
	return &diskUse{Path: path, Total: st.Blocks * bs, Free: st.Bavail * bs}
}

// meminfo: MemTotal and MemAvailable from /proc/meminfo, in bytes.
func meminfo() (total, avail int64) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0, 0
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, _ := strings.Cut(sc.Text(), ":")
		fs := strings.Fields(v)
		if len(fs) == 0 {
			continue
		}
		n, _ := strconv.ParseInt(fs[0], 10, 64)
		switch k {
		case "MemTotal":
			total = n * 1024
		case "MemAvailable":
			avail = n * 1024
		}
	}
	return
}

func loadavg() []float64 {
	b, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return nil
	}
	var out []float64
	for _, f := range strings.Fields(string(b))[:3] {
		v, _ := strconv.ParseFloat(f, 64)
		out = append(out, v)
	}
	return out
}

// adminSystem: GET /api/admin/system.
func (s *Server) adminSystem(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	now := s.takeSample() // a fresh reading; it also extends the series
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	var ru syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	host, _ := os.Hostname()
	memTotal, memAvail := meminfo()
	wd, _ := os.Getwd()
	disks := []*diskUse{}
	for _, p := range slices.Compact([]string{"/", wd, s.cfg.MediaDir}) {
		if p != "" {
			if d := disk(p); d != nil && !slices.ContainsFunc(disks, func(x *diskUse) bool { return x.Total == d.Total && x.Free == d.Free }) {
				disks = append(disks, d)
			}
		}
	}

	ps := s.db.Stat()
	type table struct {
		Name  string `json:"name"`
		Bytes int64  `json:"bytes"`
		Rows  int64  `json:"rows"`
	}
	db := map[string]any{
		"pool": map[string]any{
			"max": ps.MaxConns(), "total": ps.TotalConns(), "inUse": ps.AcquiredConns(), "idle": ps.IdleConns(),
			"acquires": ps.AcquireCount(), "waited": ps.EmptyAcquireCount(), "waitMs": ps.AcquireDuration().Milliseconds(),
		},
	}
	var size int64
	var version string
	var conns, active int
	start := time.Now()
	if err := s.db.QueryRow(ctx, `SELECT pg_database_size(current_database()), current_setting('server_version'),
		(SELECT count(*) FROM pg_stat_activity WHERE datname = current_database()),
		(SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND state = 'active')`).Scan(&size, &version, &conns, &active); err != nil {
		s.internal(w, err)
		return
	}
	db["pingMs"] = float64(time.Since(start).Microseconds()) / 1000
	db["size"], db["version"], db["connections"], db["active"] = size, version, conns, active
	tables := []table{}
	rows, err := s.db.Query(ctx, `SELECT c.relname, pg_total_relation_size(c.oid), greatest(c.reltuples, 0)::bigint
		FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE c.relkind = 'r' AND n.nspname = 'public' ORDER BY 2 DESC LIMIT 10`)
	if err != nil {
		s.internal(w, err)
		return
	}
	for rows.Next() {
		var t table
		if err := rows.Scan(&t.Name, &t.Bytes, &t.Rows); err != nil {
			rows.Close()
			s.internal(w, err)
			return
		}
		tables = append(tables, t)
	}
	rows.Close()
	db["tables"] = tables

	jobs := map[string]any{}
	byStatus := map[string]int{}
	jr, err := s.db.Query(ctx, `SELECT status, count(*) FROM jobs GROUP BY status`)
	if err != nil {
		s.internal(w, err)
		return
	}
	for jr.Next() {
		var st string
		var n int
		if err := jr.Scan(&st, &n); err != nil {
			jr.Close()
			s.internal(w, err)
			return
		}
		byStatus[st] = n
	}
	jr.Close()
	jobs["byStatus"] = byStatus
	var oldest *time.Time
	var failedDay int
	var lastErr *string
	if err := s.db.QueryRow(ctx, `SELECT (SELECT min(run_after) FROM jobs WHERE status = 'queued' AND run_after <= now()),
		(SELECT count(*) FROM jobs WHERE status = 'failed' AND updated_at > now() - interval '1 day'),
		(SELECT error FROM jobs WHERE status = 'failed' ORDER BY updated_at DESC LIMIT 1)`).Scan(&oldest, &failedDay, &lastErr); err != nil {
		s.internal(w, err)
		return
	}
	jobs["oldestQueued"], jobs["failedDay"], jobs["lastError"] = oldest, failedDay, lastErr

	p := s.chat.presence()
	people, guests := 0, 0
	for _, a := range p.Online {
		if a.Kind == "guest" {
			guests++
		} else {
			people++
		}
	}

	s.mon.mu.Lock()
	series := slices.Clone(s.mon.samples)
	s.mon.mu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"now": now.At,
		"process": map[string]any{
			"pid": os.Getpid(), "started": processStart, "go": runtime.Version(), "os": runtime.GOOS + "/" + runtime.GOARCH,
			"cpus": runtime.NumCPU(), "maxprocs": runtime.GOMAXPROCS(0), "goroutines": runtime.NumGoroutine(),
			"cpu": now.CPU, "cpuUser": time.Duration(ru.Utime.Nano()).Seconds(), "cpuSystem": time.Duration(ru.Stime.Nano()).Seconds(),
			"rss": now.RSS, "rssPeak": procStatus("VmHWM"), "threads": procThreads(),
			"heapAlloc": ms.HeapAlloc, "heapSys": ms.HeapSys, "heapObjects": ms.HeapObjects, "sys": ms.Sys, "stack": ms.StackInuse,
			"gcCount": ms.NumGC, "gcPauseTotalMs": float64(ms.PauseTotalNs) / 1e6, "gcLastPauseMs": float64(ms.PauseNs[(ms.NumGC+255)%256]) / 1e6,
			"gcCPU": ms.GCCPUFraction * 100, "nextGC": ms.NextGC,
		},
		"host": map[string]any{"name": host, "load": loadavg(), "memTotal": memTotal, "memAvailable": memAvail, "disks": disks},
		"db":   db,
		"jobs": jobs,
		"requests": map[string]any{
			"total": s.mon.requests.Load(), "4xx": s.mon.status4xx.Load(), "5xx": s.mon.status5xx.Load(),
		},
		"endpoints": s.mon.endpointRows(),
		"chat":      map[string]any{"sockets": now.Sockets, "people": people, "guests": guests, "readers": p.Readers, "discord": s.discord != nil},
		"backups":   s.backups(ctx),
		"exports":   s.exportsState(),
		"series":    series,
		"every":     sampleEvery.Seconds(),
	})
}

func procThreads() int64 {
	b, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return 0
	}
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, "Threads:"); ok {
			n, _ := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
			return n
		}
	}
	return 0
}
