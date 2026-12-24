// Package server implements the Music Intelligence HTTP API: catalogue, listening battles,
// passkey accounts and media. Ratings are computed off the request path by the
// job loop in package ratings, started from New when Config.Jobs is set.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/music-intelligence/music-intelligence/api/internal/exports"
	"github.com/music-intelligence/music-intelligence/api/internal/ratings"
)

type Config struct {
	Listen        string
	DatabaseURL   string
	MediaDir      string
	GenerationDir string   // generation/<experiment>/manifest.yaml from mib; may be absent
	RPID          string   // WebAuthn relying party ID, e.g. "localhost" or "mib.example.org"
	RPName        string   // shown by the authenticator
	Origins       []string // allowed browser origins, e.g. "http://localhost:5173"
	CookieSecure  bool
	// OAuth apps for signing in with GitHub, Google and Spotify, by provider id;
	// a provider without keys shows no button.
	Social     map[string]ProviderKeys
	SessionTTL time.Duration
	// Jobs runs the background job queue (rating votes) in this process.
	Jobs bool
	// PublicURL: the site's public address (https://…), for links that leave it, such as avatars sent to Discord.
	PublicURL string
	// The chat's Discord bridge (discord.go): a bot token, and which channels to link ("public:public").
	DiscordToken  string
	DiscordBridge string
	// Drafting News stories from posted links (news_draft.go): off without a key. Links with
	// at least NewsDraftVotes votes are drafted automatically (when Jobs is on).
	// SchemaDir: packages/schemas, the JSON schemas catalog edits are checked against.
	SchemaDir string
	// BackupDir: where deploy/backup.sh leaves the database backups, for the System page
	// (default: backups beside MEDIA_DIR, so <app>/data/backups on the server).
	BackupDir string
	// BackupKeepDays: how long backup.sh keeps them (BACKUP_KEEP_DAYS, default 14).
	BackupKeepDays int
	AnthropicKey   string
	NewsDraftVotes int
	// DiscordAlertUser: the Discord user id the bot tells about news that needs an editor (news_social.go).
	DiscordAlertUser string
	// Typefully posts stories to social networks an hour after they go live (news_social.go): off
	// without a key. The set is needed only with several; no networks means every connected one.
	TypefullyKey       string
	TypefullySet       int64
	TypefullyPlatforms []string
	// ExportsDir: where the exports worker leaves the open data's files (exports.go).
	ExportsDir string
	// OriginalsDir: the takes as the systems made them, for the torrent.
	OriginalsDir string
	// WebSeedKBps caps what the torrent's files take over HTTPS, all downloads together; 0: no cap.
	WebSeedKBps int64
	// Exports runs that worker; nil when it is off here.
	Exports *exports.Supervisor
}

type Server struct {
	cfg Config
	db  *pgxpool.Pool
	wa  *webauthn.WebAuthn
	log *slog.Logger
	bg  sync.WaitGroup // background jobs, waited for on Close
	// routes: the API's handlers without middleware, for MCP tools to call as the judge.
	routes http.Handler
	// chat: the community chat's open sockets (see chat.go).
	chat *chatHub
	// discord: the chat's bridge with Discord; nil without a bot token.
	discord *discordBridge
	// links: fetches the chat's link previews, one at a time (linkpreview.go).
	links *linkFetcher
	// drafter: drafts News stories from posted links; nil without an Anthropic key.
	drafter *newsDrafter
	// typefully: schedules stories' social posts (news_social.go); nil without a key.
	typefully  *typefully
	socialTold time.Time          // when its last refusal was reported
	alertVia   func(string) error // tests: instead of Discord
	// schemas: the catalog's JSON schemas, by file name (catalog_edit.go); nil if not found.
	schemas map[string]*jsonschema.Schema
	// mon: process and request metrics for the admin System page (system.go).
	mon *monitor
	// cache: public answers kept for a few seconds (shared.go).
	cache *sharedCache
	// seeds: the files the torrent's web seed serves (exports.go).
	seeds webSeeds
	// seedSpeed: the speed the web seed's downloads share.
	seedSpeed *throttle
	// stop ends the chat's helpers (link previews, the Discord bridge), so Close need not wait for the start context.
	stop context.CancelFunc
}

func New(ctx context.Context, cfg Config, log *slog.Logger) (*Server, error) {
	db, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(ctx); err != nil {
		return nil, err
	}
	wa, err := webauthn.New(&webauthn.Config{RPID: cfg.RPID, RPDisplayName: cfg.RPName, RPOrigins: cfg.Origins})
	if err != nil {
		return nil, err
	}
	s := &Server{cfg: cfg, db: db, wa: wa, log: log, chat: newChatHub(), mon: newMonitor(), cache: newSharedCache()}
	if s.discord, err = newDiscordBridge(s, cfg.DiscordToken, cfg.DiscordBridge); err != nil {
		return nil, err
	}
	helpers, stop := context.WithCancel(ctx)
	s.stop = stop
	s.links = newLinkFetcher(s)
	if sch, err := catalogSchemas(findSchemaDir(cfg.SchemaDir)); err != nil {
		log.Warn("catalog schemas not loaded: catalog edits are refused", "err", err)
	} else {
		s.schemas = sch
	}
	s.seedSpeed = newThrottle(cfg.WebSeedKBps)
	s.typefully = newTypefully(cfg.TypefullyKey, cfg.TypefullySet, cfg.TypefullyPlatforms)
	if cfg.Jobs {
		s.bg.Add(1)
		go func() {
			defer s.bg.Done()
			s.newsLoop(helpers)
		}()
	}
	s.drafter = newNewsDrafter(cfg.AnthropicKey, cfg.NewsDraftVotes)
	if s.drafter != nil && cfg.Jobs {
		s.bg.Add(1)
		go func() {
			defer s.bg.Done()
			s.draftLoop(helpers)
		}()
	}
	s.bg.Add(1)
	go func() {
		defer s.bg.Done()
		s.links.run(helpers)
	}()
	s.bg.Add(1)
	go func() {
		defer s.bg.Done()
		s.sampleLoop(helpers)
	}()
	if s.discord != nil {
		s.bg.Add(1)
		go func() {
			defer s.bg.Done()
			s.discord.run(helpers)
		}()
	}
	if cfg.Exports != nil {
		s.bg.Add(1)
		go func() {
			defer s.bg.Done()
			cfg.Exports.Start(helpers)
		}()
	}
	if cfg.Jobs {
		// Votes queue a ratings job; leaderboards are recomputed here, off the request path.
		s.bg.Add(1)
		go func() {
			defer s.bg.Done()
			ratings.Work(ctx, db, log.With("part", "jobs"), 5*time.Second)
		}()
	}
	return s, nil
}

// Close waits for a running job to finish (ctx must be cancelled first), then closes the database.
func (s *Server) Close() {
	s.chat.closeAll()
	if s.stop != nil {
		s.stop()
	}
	s.bg.Wait()
	s.db.Close()
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.health)

	// Catalogue (declarations synced from benchmark/*.yaml).
	mux.HandleFunc("GET /api/families", s.shared(60*time.Second, s.listFamilies))
	mux.HandleFunc("GET /api/families/{slug}", s.shared(30*time.Second, s.getFamily))
	mux.HandleFunc("GET /api/families/{slug}/leaderboard", s.shared(10*time.Second, s.getFamilyLeaderboard))
	mux.HandleFunc("GET /api/families/{slug}/history", s.shared(60*time.Second, s.getFamilyHistory))
	mux.HandleFunc("GET /api/leaderboards", s.shared(10*time.Second, s.listLeaderboards))
	mux.HandleFunc("GET /api/data", s.openData)
	mux.HandleFunc("GET /api/data/systems.csv", s.openDataSystemsCSV)
	mux.HandleFunc("GET /api/data/weeks.csv", s.openDataWeeksCSV)
	// The daily database dump and the torrent of every take (exports.go).
	mux.HandleFunc("GET /api/data/exports", s.dataExports)
	mux.HandleFunc("GET /api/data/music-intelligence.sqlite.gz", s.dataDump(func(d *exports.Dump) exports.File { return d.SQLite }, "application/gzip"))
	mux.HandleFunc("GET /api/data/music-intelligence.csv.zip", s.dataDump(func(d *exports.Dump) exports.File { return d.CSV }, "application/zip"))
	mux.HandleFunc("GET /api/data/takes.torrent", s.dataTorrent)
	mux.HandleFunc("GET /api/data/takes.rss", s.dataTorrentFeed)
	mux.HandleFunc("GET /api/data/torrents/{version}", s.dataTorrentVersion)
	mux.HandleFunc("GET /api/data/files/{version}/{path...}", s.dataFile)
	mux.HandleFunc("GET /api/briefs", s.listBriefs)
	mux.HandleFunc("GET /api/briefs/{id}", s.getBrief)
	mux.HandleFunc("GET /api/systems", s.shared(30*time.Second, s.listSystems))
	mux.HandleFunc("GET /api/systems/{provider}/{name}", s.getSystem)
	mux.HandleFunc("GET /api/vendors", s.shared(30*time.Second, s.listVendors))
	mux.HandleFunc("GET /api/services", s.shared(30*time.Second, s.listServices))
	mux.HandleFunc("GET /api/services/{id}", s.getService)
	mux.HandleFunc("GET /api/vendors/{id}", s.forAdmins(s.getVendor, s.getVendor))
	mux.HandleFunc("GET /api/models/{vendor}/{name}", s.forAdmins(s.getModel, s.getModel))
	mux.HandleFunc("GET /api/datasets", s.forAdmins(onlyDatasets(s.listDatasets), s.shared(30*time.Second, onlyDatasets(s.listDatasets))))
	mux.HandleFunc("GET /api/datasets/{id}", s.forAdmins(onlyDatasets(s.getDataset), onlyDatasets(s.getDataset)))
	mux.HandleFunc("GET /api/papers", s.forAdmins(onlyPapers(s.listPapers), s.shared(30*time.Second, onlyPapers(s.listPapers))))
	mux.HandleFunc("GET /api/papers/{id}", s.forAdmins(onlyPapers(s.getPaper), onlyPapers(s.getPaper)))
	mux.HandleFunc("GET /api/catalog", s.forAdmins(s.catalog, s.shared(30*time.Second, s.catalog)))
	mux.HandleFunc("GET /api/counts", s.forAdmins(s.counts, s.shared(30*time.Second, s.counts)))
	mux.HandleFunc("GET /api/chat/channels", s.listChatChannels)
	mux.HandleFunc("GET /api/chat/channels/{slug}/messages", s.chatMessages)
	mux.HandleFunc("GET /api/chat/socket", s.chatSocket)
	mux.HandleFunc("GET /api/chat/link-image", s.chatLinkImage)
	mux.HandleFunc("GET /api/capabilities", s.capabilities)
	mux.HandleFunc("GET /api/speed", s.speed)
	mux.HandleFunc("PUT /api/models/{vendor}/{name}/interest", s.requireUser(s.setInterest))
	mux.HandleFunc("GET /api/experiments", s.shared(15*time.Second, s.listExperiments))
	mux.HandleFunc("GET /api/experiments/{id}", s.getExperiment)
	mux.HandleFunc("GET /api/experiments/{id}/leaderboard", s.shared(10*time.Second, s.getLeaderboard))

	// News: articles and short news on music AI (news.go).
	mux.HandleFunc("GET /api/news", s.shared(30*time.Second, s.listNews))
	mux.HandleFunc("GET /api/news/{slug}", s.shared(30*time.Second, s.getNews))
	mux.HandleFunc("GET /api/news/{slug}/comments", s.listComments(s.storyThread))
	mux.HandleFunc("POST /api/news/{slug}/comments", s.requireUser(s.postComment(s.storyThread)))
	// Links judges post for News, with votes and a discussion; the best become stories (news_links.go).
	mux.HandleFunc("GET /api/links", s.listNewsLinks)
	mux.HandleFunc("POST /api/links", s.requireUser(s.postNewsLink))
	mux.HandleFunc("GET /api/links/{id}", s.getNewsLink)
	mux.HandleFunc("DELETE /api/links/{id}", s.requireUser(s.deleteNewsLink))
	mux.HandleFunc("POST /api/links/{id}/vote", s.requireUser(s.voteNewsLink))
	mux.HandleFunc("GET /api/links/{id}/comments", s.listComments(s.linkThread))
	mux.HandleFunc("POST /api/links/{id}/comments", s.requireUser(s.postComment(s.linkThread)))
	mux.HandleFunc("GET /api/admin/news/links", s.requireAdmin(s.adminNewsLinks))
	mux.HandleFunc("PATCH /api/admin/news/links/{id}", s.requireAdmin(s.adminSetNewsLink))
	mux.HandleFunc("POST /api/admin/news/links/{id}/draft", s.requireAdmin(s.adminDraftNewsLink))
	mux.HandleFunc("DELETE /api/news/comments/{id}", s.requireUser(s.deleteNewsComment))
	mux.HandleFunc("GET /api/admin/news", s.requireAdmin(s.adminListNews))
	mux.HandleFunc("POST /api/admin/news", s.requireAdmin(s.adminSaveNews))
	mux.HandleFunc("GET /api/admin/news/{id}", s.requireAdmin(s.adminGetNews))
	mux.HandleFunc("PUT /api/admin/news/{id}", s.requireAdmin(s.adminSaveNews))
	mux.HandleFunc("DELETE /api/admin/news/{id}", s.requireAdmin(s.adminDeleteNews))

	// Ideas: what to build next, with upvotes (ideas.go).
	mux.HandleFunc("GET /api/ideas", s.listIdeas)
	mux.HandleFunc("POST /api/ideas", s.requireUser(s.postIdea))
	mux.HandleFunc("POST /api/ideas/{id}/vote", s.requireUser(s.voteIdea))
	mux.HandleFunc("PATCH /api/ideas/{id}", s.requireAdmin(s.updateIdea))
	mux.HandleFunc("DELETE /api/ideas/{id}", s.requireUser(s.deleteIdea))

	// Listening battles.
	mux.HandleFunc("POST /api/battles", s.requireUser(s.nextBattle))
	mux.HandleFunc("POST /api/battles/options", s.requireUser(s.battleOptions))
	mux.HandleFunc("GET /api/battles/{id}", s.getBattle)
	mux.HandleFunc("POST /api/battles/{id}/vote", s.requireUser(s.vote))
	mux.HandleFunc("POST /api/battles/{id}/skip", s.requireUser(s.skipBattle))
	mux.HandleFunc("POST /api/battles/{id}/put-back", s.requireUser(s.putBackBattle))

	// Passkey accounts.
	mux.HandleFunc("GET /api/usernames/{name}", s.usernameAvailable)
	mux.HandleFunc("POST /api/auth/register/begin", s.registerBegin)
	mux.HandleFunc("POST /api/auth/register/finish", s.registerFinish)
	mux.HandleFunc("POST /api/auth/login/begin", s.loginBegin)
	mux.HandleFunc("POST /api/auth/login/finish", s.loginFinish)
	mux.HandleFunc("POST /api/auth/logout", s.logout)
	mux.HandleFunc("GET /api/auth/link/{token}", s.loginLink)
	mux.HandleFunc("GET /api/auth/providers", s.socialProviders)
	mux.HandleFunc("GET /api/auth/pending", s.socialPending)
	mux.HandleFunc("POST /api/auth/pending", s.socialFinish)
	mux.HandleFunc("GET /api/auth/social/{provider}/start", s.socialStart)
	mux.HandleFunc("GET /api/auth/social/{provider}/callback", s.socialCallback)
	mux.HandleFunc("GET /api/me/identities", s.requireUser(s.myIdentities))
	mux.HandleFunc("DELETE /api/me/identities/{provider}", s.requireUser(s.unlinkIdentity))

	mux.HandleFunc("GET /api/me", s.requireUser(s.me))
	mux.HandleFunc("PATCH /api/me", s.requireUser(s.updateMe))
	mux.HandleFunc("PUT /api/me/avatar", s.requireUser(s.putAvatar))
	mux.HandleFunc("DELETE /api/me/avatar", s.requireUser(s.deleteAvatar))
	mux.HandleFunc("GET /api/me/passkeys", s.requireUser(s.listPasskeys))
	mux.HandleFunc("POST /api/me/passkeys/begin", s.requireUser(s.addPasskeyBegin))
	mux.HandleFunc("POST /api/me/passkeys/finish", s.requireUser(s.addPasskeyFinish))
	mux.HandleFunc("DELETE /api/me/passkeys/{id}", s.requireUser(s.deletePasskey))
	mux.HandleFunc("GET /api/users/{username}", s.getUser)
	mux.HandleFunc("GET /api/users/{username}/taste", s.userTaste)
	mux.HandleFunc("GET /api/users/{username}/battles", s.userBattles)
	mux.HandleFunc("GET /api/judges", s.judges)

	// Guests: battles without an account (votes kept, never rated).
	mux.HandleFunc("POST /api/guest", s.startGuest)
	mux.HandleFunc("GET /api/rules", s.rules)
	mux.HandleFunc("GET /api/github", s.github)
	mux.HandleFunc("POST /api/me/rules", s.requireUser(s.acceptRules))
	mux.HandleFunc("POST /api/me/trial-votes", s.requireUser(s.countTrialVotes))
	mux.HandleFunc("POST /api/me/setup-checks", s.requireUser(s.saveSetupCheck))
	mux.HandleFunc("DELETE /api/me", s.requireUser(s.removeMe))
	mux.HandleFunc("GET /api/me/battles", s.requireUser(s.myBattles))
	mux.HandleFunc("GET /api/me/taste", s.requireUser(s.myTaste))
	mux.HandleFunc("GET /api/me/profile", s.requireUser(s.myProfile))
	mux.HandleFunc("GET /api/me/xp", s.requireUser(s.myXP))
	mux.HandleFunc("PUT /api/me/profile", s.requireUser(s.saveProfile))

	mux.HandleFunc("GET /api/media/{key...}", s.media)
	// The catalog, edited in the database (catalog_edit.go).
	mux.HandleFunc("GET /api/admin/catalog", s.requireCatalog(s.adminCatalog))
	mux.HandleFunc("GET /api/admin/catalog/{kind}/{id...}", s.requireCatalog(s.adminCatalogGet))
	mux.HandleFunc("PUT /api/admin/catalog/{kind}/{id...}", s.requireCatalog(s.adminCatalogPut))
	mux.HandleFunc("DELETE /api/admin/catalog/{kind}/{id...}", s.requireCatalog(s.adminCatalogDelete))
	mux.HandleFunc("POST /api/admin/catalog-media", s.requireCatalog(s.adminCatalogMedia))
	mux.HandleFunc("GET /api/catalog/history", s.forAdmins(s.catalogHistory, s.shared(30*time.Second, s.catalogHistory)))
	mux.HandleFunc("GET /api/catalog/revisions/{id}", s.forAdmins(s.catalogRevisionGet, s.shared(5*time.Minute, s.catalogRevisionGet)))
	mux.HandleFunc("GET /api/data/catalog.json", s.shared(time.Minute, s.catalogExport))

	mux.HandleFunc("GET /api/admin/battles", s.requireAdmin(s.adminBattles))
	mux.HandleFunc("GET /api/admin/overview", s.requireAdmin(s.adminOverview))
	mux.HandleFunc("GET /api/admin/system", s.requireAdmin(s.adminSystem))
	mux.HandleFunc("POST /api/admin/exports/run", s.requireAdmin(s.adminRunExports))
	mux.HandleFunc("GET /api/admin/setup-checks", s.requireAdmin(s.adminSetupChecks))
	mux.HandleFunc("GET /api/admin/take", s.requireAdmin(s.adminTake))
	mux.HandleFunc("GET /api/admin/takes", s.requireAdmin(s.adminTakes))
	mux.HandleFunc("GET /api/admin/planner", s.requireAdmin(s.adminPlanner))
	mux.HandleFunc("GET /api/admin/battles/{id}", s.requireAdmin(s.adminBattle))
	mux.HandleFunc("GET /api/admin/users", s.requireAdmin(s.adminUsers))
	mux.HandleFunc("POST /api/admin/users", s.requireAdmin(s.adminCreateService))
	mux.HandleFunc("POST /api/admin/users/{id}/keys", s.requireAdmin(s.adminCreateKey))
	mux.HandleFunc("DELETE /api/admin/keys/{id}", s.requireAdmin(s.adminRevokeKey))

	// AI judges through MCP (mcp.go); the key comes in the header or the path.
	mux.HandleFunc("/api/mcp", s.mcp)
	mux.HandleFunc("/api/mcp/{key}", s.mcp)
	// OAuth for MCP clients (oauth.go); /.well-known/… is served by the web app from here.
	mux.HandleFunc("GET /api/well-known/oauth-protected-resource", s.protectedResource)
	mux.HandleFunc("GET /api/well-known/oauth-protected-resource/api/mcp", s.protectedResource)
	mux.HandleFunc("GET /api/well-known/oauth-authorization-server", s.authorizationServer)
	mux.HandleFunc("POST /api/oauth/register", s.oauthRegister)
	mux.HandleFunc("POST /api/oauth/token", s.oauthToken)
	mux.HandleFunc("GET /api/oauth/authorize", s.requireUser(s.oauthAuthorizeInfo))
	mux.HandleFunc("POST /api/oauth/authorize", s.requireUser(s.oauthAuthorizeDecide))
	mux.HandleFunc("GET /api/me/connections", s.requireUser(s.myConnections))
	mux.HandleFunc("DELETE /api/me/connections/{id}", s.requireUser(s.revokeConnection))

	s.routes = mux

	return s.versioned(s.logRequests(s.securityHeaders(s.checkOrigin(tapPattern(mux)))))
}

// securityHeaders: the API only ever answers with JSON or media, never a page,
// so nothing from it may run scripts, be framed or be sniffed into another type.
// HSTS only when cookies are Secure, that is behind HTTPS.
func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; sandbox")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		// Audio and pictures are open data: other sites may embed them.
		if !strings.HasPrefix(r.URL.Path, "/api/media/") {
			h.Set("Cross-Origin-Resource-Policy", "same-site")
		}
		if s.cfg.CookieSecure {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		next.ServeHTTP(w, r)
	})
}

// ── middleware ────────────────────────────────────────────────

// checkOrigin rejects state-changing requests from foreign origins (CSRF guard,
// on top of SameSite=Lax session cookies).
func (s *Server) checkOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			// MCP never uses the session cookie (only a key), so there is nothing to forge.
			if o := r.Header.Get("Origin"); o != "" && !slices.Contains(s.cfg.Origins, o) && !cookieless(r.URL.Path) {
				writeErr(w, http.StatusForbidden, "bad_origin", "Request origin is not allowed.")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) { w.status = code; w.ResponseWriter.WriteHeader(code) }

// Unwrap lets the chat's WebSocket take over the connection underneath.
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		pattern := new(string)
		r = r.WithContext(context.WithValue(r.Context(), patternKey{}, pattern))
		next.ServeHTTP(sw, r)
		// A socket's lifetime is not a response time, nor is how long a big download takes.
		if !strings.HasPrefix(r.URL.Path, "/api/chat/socket") && !isDownload(r.URL.Path) {
			d := time.Since(start)
			s.mon.record(sw.status, d)
			s.mon.endpoint(*pattern, sw.status, d)
		}
		// An admin change (the catalogue, a benchmark's status) shows at once, not when kept answers expire.
		if r.Method != http.MethodGet && r.Method != http.MethodHead && sw.status < 300 && strings.HasPrefix(r.URL.Path, "/api/admin/") {
			s.cache.forget()
		}
		if !(strings.HasPrefix(r.URL.Path, "/api/media/") || strings.HasPrefix(r.URL.Path, "/api/data/files/")) || sw.status >= 400 {
			path := r.URL.Path
			if isMCP(path) {
				path = "/api/mcp" // the path may hold a judge's key
			}
			s.log.Info("http", "method", r.Method, "path", path, "status", sw.status, "ms", time.Since(start).Milliseconds())
		}
	})
}

// ── helpers ───────────────────────────────────────────────────

// isDownload: the open data's files (exports.go).
func isDownload(path string) bool {
	return strings.HasPrefix(path, "/api/data/files/") || strings.HasPrefix(path, "/api/data/music-intelligence.")
}

func isMCP(path string) bool { return path == "/api/mcp" || strings.HasPrefix(path, "/api/mcp/") }

// cookieless: endpoints that never read the session cookie, so a foreign origin cannot forge anything.
func cookieless(path string) bool {
	return isMCP(path) || path == "/api/oauth/token" || path == "/api/oauth/register"
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	if w.Header().Get("Cache-Control") == "" {
		w.Header().Set("Cache-Control", "no-store")
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]string{"error": msg, "code": code})
}

func (s *Server) internal(w http.ResponseWriter, err error) {
	s.log.Error("internal error", "err", err)
	writeErr(w, http.StatusInternalServerError, "internal", "Something went wrong.")
}

func readJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 64<<10))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func isNotFound(err error) bool { return errors.Is(err, pgx.ErrNoRows) }

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if err := s.db.Ping(r.Context()); err != nil {
		writeErr(w, http.StatusServiceUnavailable, "db", "Database unavailable.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func mediaURL(key string) string { return "/api/media/" + key }
