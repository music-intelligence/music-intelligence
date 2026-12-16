package server

// Link previews in the chat, like Discord's embeds: for each link in a
// message (up to three; a link written <like this> is not previewed),
// linkmetadata.com reads the page's title, description and picture. Each
// URL is fetched once and kept in chat_link_previews; a page flagged adult,
// a security threat or a suspicious domain gets no preview.
//
// Pictures are served through /api/chat/link-image, never straight from the
// linked site, so readers' browsers only talk to Music Intelligence. That endpoint serves
// only pictures of previews already kept (it is no open proxy), only PNG,
// JPEG, GIF and WebP, and refuses addresses inside private networks.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
)

const (
	linkMetaAPI     = "https://api.linkmetadata.com/v1/metadata"
	linkMaxPerMsg   = 3
	linkFetchEvery  = 600 * time.Millisecond // stays under the service's 20 requests per 10 s
	linkRefresh     = 7 * 24 * time.Hour
	linkRetryFailed = 6 * time.Hour
	linkImageMax    = 5 << 20
)

type linkPreview struct {
	URL         string `json:"url"`
	Site        string `json:"site"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	Image       string `json:"image,omitempty"` // a /api/chat/link-image address
	ImageW      int    `json:"imageW,omitempty"`
	ImageH      int    `json:"imageH,omitempty"`
	// Large: show the picture full width (a "summary_large_image" card, or a wide picture).
	Large   bool   `json:"large,omitempty"`
	Favicon string `json:"favicon,omitempty"`
	Color   string `json:"color,omitempty"`
}

// stored: what is kept for a URL, with the pictures' original addresses.
type storedPreview struct {
	linkPreview
	ImageSrc   string `json:"imageSrc,omitempty"`
	FaviconSrc string `json:"faviconSrc,omitempty"`
}

var (
	reCodeBlock = regexp.MustCompile("(?s)```.*?```")
	reCodeSpan  = regexp.MustCompile("`[^`\n]*`")
	reMdLink    = regexp.MustCompile(`\]\(\s*<?(https?://[^\s<>()]+)>?\s*\)`)
	reBareLink  = regexp.MustCompile(`(?i)(^|[^A-Za-z0-9_</])(https?://[^\s<>"]+)`)
	reSpoiler   = regexp.MustCompile(`(?s)\|\|.*?\|\|`)
)

// linkURLs: the links in a message to preview, in order, at most three.
// Code, spoilers and <links written to stay unpreviewed> are skipped.
func linkURLs(body string) []string {
	body = reCodeBlock.ReplaceAllString(body, " ")
	body = reCodeSpan.ReplaceAllString(body, " ")
	body = reSpoiler.ReplaceAllString(body, " ")
	type hit struct {
		at  int
		url string
	}
	var hits []hit
	for _, m := range reMdLink.FindAllStringSubmatchIndex(body, -1) {
		hits = append(hits, hit{m[2], body[m[2]:m[3]]})
	}
	for _, m := range reBareLink.FindAllStringSubmatchIndex(body, -1) {
		hits = append(hits, hit{m[4], trimLink(body[m[4]:m[5]])})
	}
	// In order of appearance.
	for i := 1; i < len(hits); i++ {
		for j := i; j > 0 && hits[j].at < hits[j-1].at; j-- {
			hits[j], hits[j-1] = hits[j-1], hits[j]
		}
	}
	seen := map[string]bool{}
	var out []string
	for _, h := range hits {
		u, err := url.Parse(h.url)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || len(h.url) > 2000 {
			continue
		}
		if !seen[h.url] {
			seen[h.url] = true
			out = append(out, h.url)
		}
		if len(out) == linkMaxPerMsg {
			break
		}
	}
	return out
}

// trimLink drops trailing punctuation, and a closing bracket without its opening one (as the chat's markdown does).
func trimLink(s string) string {
	for len(s) > 0 {
		last := s[len(s)-1]
		switch {
		case strings.IndexByte(".,!?;:'\"*_~", last) >= 0:
			s = s[:len(s)-1]
		case last == ')' && strings.Count(s, "(") < strings.Count(s, ")"):
			s = s[:len(s)-1]
		default:
			return s
		}
	}
	return s
}

// ── fetching ──────────────────────────────────────────────────

type linkFetcher struct {
	s        *Server
	client   *http.Client
	queue    chan linkJob
	mu       sync.Mutex
	inflight map[string]bool
}

type linkJob struct {
	url string
	// done: called after the fetch (successful or not), to tell open chats.
	done func()
}

func newLinkFetcher(s *Server) *linkFetcher {
	return &linkFetcher{s: s, client: &http.Client{Timeout: 15 * time.Second}, queue: make(chan linkJob, 256), inflight: map[string]bool{}}
}

func (f *linkFetcher) run(ctx context.Context) {
	tick := time.NewTicker(linkFetchEvery)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case job := <-f.queue:
			f.fetch(ctx, job.url)
			f.mu.Lock()
			delete(f.inflight, job.url)
			f.mu.Unlock()
			if job.done != nil {
				job.done()
			}
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
		}
	}
}

func (f *linkFetcher) fetch(ctx context.Context, link string) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	p, err := f.lookup(ctx, link)
	if err != nil {
		f.s.log.Info("link preview: none", "url", link, "err", err)
		_, _ = f.s.db.Exec(ctx, `INSERT INTO chat_link_previews (url, ok, data) VALUES ($1, false, NULL)
			ON CONFLICT (url) DO UPDATE SET ok = false, data = NULL, fetched_at = now()`, link)
		return
	}
	data, _ := json.Marshal(p)
	_, _ = f.s.db.Exec(ctx, `INSERT INTO chat_link_previews (url, ok, data) VALUES ($1, true, $2)
		ON CONFLICT (url) DO UPDATE SET ok = true, data = $2, fetched_at = now()`, link, data)
}

type linkMetaImage struct {
	URL    *string  `json:"url"`
	Width  *float64 `json:"width"`
	Height *float64 `json:"height"`
}

type linkMeta struct {
	Title       *string           `json:"title"`
	Description *string           `json:"description"`
	URL         string            `json:"url"`
	Image       *linkMetaImage    `json:"image"`
	Type        *string           `json:"type"`
	Favicon     json.RawMessage   `json:"favicon"`
	OG          map[string]string `json:"og"`
	Twitter     map[string]string `json:"twitter"`
	SafetyTags  []string          `json:"safety_tags"`
}

var errUnsafe = errors.New("flagged unsafe")

// lookup asks linkmetadata.com about a page and keeps what a preview shows.
func (f *linkFetcher) lookup(ctx context.Context, link string) (*storedPreview, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, linkMetaAPI+"?prefer=og&url="+url.QueryEscape(link), nil)
	req.Header.Set("Accept", "application/json")
	res, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("linkmetadata: %s", res.Status)
	}
	var m linkMeta
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&m); err != nil {
		return nil, err
	}
	return previewFrom(link, m)
}

func previewFrom(link string, m linkMeta) (*storedPreview, error) {
	if len(m.SafetyTags) > 0 {
		return nil, errUnsafe
	}
	u, _ := url.Parse(link)
	p := &storedPreview{linkPreview: linkPreview{URL: link, Site: strings.TrimPrefix(u.Hostname(), "www.")}}
	if n := strings.TrimSpace(m.OG["og:site_name"]); n != "" {
		p.Site = n
	}
	p.Site = clipLine(p.Site, 60)
	p.Title = clipLine(deref(m.Title), 200)
	p.Description = clipLine(deref(m.Description), 350)
	p.Color = themeColor(m.OG["theme-color"])
	if m.Image != nil && m.Image.URL != nil && webURL(*m.Image.URL) {
		p.ImageSrc = *m.Image.URL
		if m.Image.Width != nil && m.Image.Height != nil && *m.Image.Width > 0 && *m.Image.Height > 0 {
			p.ImageW, p.ImageH = int(*m.Image.Width), int(*m.Image.Height)
		}
		p.Large = m.Twitter["twitter:card"] == "summary_large_image" || deref(m.Type) == "summary_large_image" || (p.ImageW >= 400 && p.ImageW > p.ImageH)
	}
	var fav linkMetaImage
	if json.Unmarshal(m.Favicon, &fav) == nil && fav.URL != nil && webURL(*fav.URL) {
		p.FaviconSrc = *fav.URL
	}
	if p.Title == "" && p.Description == "" && p.ImageSrc == "" {
		return nil, errors.New("nothing to show")
	}
	return p, nil
}

func webURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" && u.User == nil && len(s) <= 2000
}

// clipLine: text on one line, spaces collapsed, at most n characters.
func clipLine(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > n {
		s = string([]rune(s)[:n-1]) + "…"
	}
	return s
}

var reHexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func themeColor(s string) string {
	if reHexColor.MatchString(s) {
		return s
	}
	return ""
}

// ── attaching ─────────────────────────────────────────────────

// outsideLinks: the links to preview, leaving out Music Intelligence's own pages (the chat shows those as chips).
func (s *Server) outsideLinks(body string) []string {
	own := map[string]bool{"musicintelligence.xyz": true, "www.musicintelligence.xyz": true}
	for _, o := range append([]string{s.cfg.PublicURL}, s.cfg.Origins...) {
		if u, err := url.Parse(o); err == nil && u.Host != "" {
			own[strings.ToLower(u.Host)] = true
		}
	}
	var out []string
	for _, l := range linkURLs(body) {
		if u, err := url.Parse(l); err == nil && !own[strings.ToLower(u.Host)] {
			out = append(out, l)
		}
	}
	return out
}

func linkImageURL(src string) string {
	if src == "" {
		return ""
	}
	return "/api/chat/link-image?u=" + url.QueryEscape(src)
}

// attachPreviews fills in the kept previews of the messages' links.
func (s *Server) attachPreviews(ctx context.Context, msgs []chatMessage) {
	want := map[string]bool{}
	per := make([][]string, len(msgs))
	for i := range msgs {
		per[i] = s.outsideLinks(msgs[i].Body)
		for _, u := range per[i] {
			want[u] = true
		}
	}
	if len(want) == 0 {
		return
	}
	urls := make([]string, 0, len(want))
	for u := range want {
		urls = append(urls, u)
	}
	rows, err := s.db.Query(ctx, `SELECT url, data FROM chat_link_previews WHERE url = ANY($1) AND ok`, urls)
	if err != nil {
		return
	}
	defer rows.Close()
	got := map[string]linkPreview{}
	for rows.Next() {
		var u string
		var p storedPreview
		if rows.Scan(&u, &p) == nil {
			lp := p.linkPreview
			lp.Image, lp.Favicon = linkImageURL(p.ImageSrc), linkImageURL(p.FaviconSrc)
			got[u] = lp
		}
	}
	for i := range msgs {
		for _, u := range per[i] {
			if p, ok := got[u]; ok {
				msgs[i].Previews = append(msgs[i].Previews, p)
			}
		}
	}
}

// previewLinks fetches what a new or edited message links to and is not
// kept yet (or is old); once done, open chats get the message's previews.
func (s *Server) previewLinks(m *chatMessage) {
	if s.links == nil {
		return
	}
	urls := s.outsideLinks(m.Body)
	if len(urls) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	fresh := map[string]bool{}
	rows, err := s.db.Query(ctx, `SELECT url FROM chat_link_previews WHERE url = ANY($1)
		AND fetched_at > now() - CASE WHEN ok THEN $2::interval ELSE $3::interval END`, urls, linkRefresh.String(), linkRetryFailed.String())
	if err != nil {
		return
	}
	for rows.Next() {
		var u string
		if rows.Scan(&u) == nil {
			fresh[u] = true
		}
	}
	rows.Close()
	var todo []string
	for _, u := range urls {
		if !fresh[u] {
			todo = append(todo, u)
		}
	}
	if len(todo) == 0 {
		return
	}
	var left sync.WaitGroup
	f := s.links
	for _, u := range todo {
		f.mu.Lock()
		busy := f.inflight[u]
		f.inflight[u] = true
		f.mu.Unlock()
		if busy {
			continue
		}
		left.Add(1)
		select {
		case f.queue <- linkJob{url: u, done: left.Done}:
		default:
			left.Done()
		}
	}
	id, channel := m.ID, m.Channel
	go func() {
		left.Wait()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		msg, err := s.chatMessage(ctx, id)
		if err != nil || msg == nil || len(msg.Previews) == 0 {
			return
		}
		s.chat.broadcast(map[string]any{"type": "previews", "channel": channel, "id": id, "previews": msg.Previews}, nil)
	}()
}

// ── pictures ──────────────────────────────────────────────────

var linkImageTypes = map[string]bool{"image/png": true, "image/jpeg": true, "image/gif": true, "image/webp": true}

// publicOnly refuses connections to loopback, private, link-local and other
// non-public addresses, whatever a name resolves to (and after redirects).
func publicOnly(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	if ip == nil || ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() || ip.IsUnspecified() || ip.IsInterfaceLocalMulticast() || isCGNAT(ip) {
		return fmt.Errorf("address not public: %s", host)
	}
	return nil
}

func isCGNAT(ip net.IP) bool {
	v4 := ip.To4()
	return v4 != nil && v4[0] == 100 && v4[1]&0xC0 == 64
}

var linkImageClient = &http.Client{
	Timeout: 15 * time.Second,
	Transport: &http.Transport{
		Proxy:                 nil,
		DialContext:           (&net.Dialer{Timeout: 5 * time.Second, Control: publicOnly}).DialContext,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: 10 * time.Second,
		MaxIdleConns:          16,
	},
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 3 {
			return errors.New("too many redirects")
		}
		return nil
	},
}

// GET /api/chat/link-image?u=<picture of a kept preview>
func (s *Server) chatLinkImage(w http.ResponseWriter, r *http.Request) {
	src := r.URL.Query().Get("u")
	if !webURL(src) {
		writeErr(w, http.StatusBadRequest, "bad_url", "Unknown picture.")
		return
	}
	if ok, _ := limits.take("linkimg|"+clientAddr(r), 120, time.Minute, time.Now()); !ok {
		writeErr(w, http.StatusTooManyRequests, "slow_down", "Too many pictures at once.")
		return
	}
	var known bool
	if err := s.db.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM chat_link_previews WHERE ok
		AND (data->>'imageSrc' = $1 OR data->>'faviconSrc' = $1))`, src).Scan(&known); err != nil {
		s.internal(w, err)
		return
	} else if !known {
		writeErr(w, http.StatusNotFound, "not_found", "Unknown picture.")
		return
	}
	req, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, src, nil)
	req.Header.Set("Accept", "image/webp,image/png,image/jpeg,image/gif")
	req.Header.Set("User-Agent", "MIB-link-preview/1.0 (+https://musicintelligence.xyz)")
	res, err := linkImageClient.Do(req)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "unreachable", "The picture could not be loaded.")
		return
	}
	defer res.Body.Close()
	ct := strings.ToLower(strings.TrimSpace(strings.Split(res.Header.Get("Content-Type"), ";")[0]))
	if res.StatusCode != http.StatusOK || !linkImageTypes[ct] || res.ContentLength > linkImageMax {
		writeErr(w, http.StatusBadGateway, "not_image", "Not a picture we show.")
		return
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, linkImageMax+1))
	if err != nil || len(data) > linkImageMax {
		writeErr(w, http.StatusBadGateway, "too_large", "The picture is too large.")
		return
	}
	// Trust the bytes, not the header: they must be one of the four kinds too.
	if sniffed := http.DetectContentType(data); !linkImageTypes[sniffed] {
		writeErr(w, http.StatusBadGateway, "not_image", "Not a picture we show.")
		return
	} else {
		ct = sniffed
	}
	h := w.Header()
	h.Set("Content-Type", ct)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	h.Set("Cache-Control", "public, max-age=86400")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
