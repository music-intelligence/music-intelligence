// Command api serves the Music Intelligence HTTP API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/music-intelligence/music-intelligence/api/internal/exports"
	"github.com/music-intelligence/music-intelligence/api/internal/server"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if len(os.Args) > 1 && os.Args[1] == "exports" {
		runExports(log.With("part", "exports"))
		return
	}
	cfg := server.Config{
		Listen:         env("LISTEN", "127.0.0.1:8787"),
		DatabaseURL:    env("DATABASE_URL", "postgres://mib@localhost:54329/mib?sslmode=disable"),
		MediaDir:       env("MEDIA_DIR", "../.data/media"),
		SchemaDir:      env("SCHEMA_DIR", ""),
		BackupDir:      env("BACKUP_DIR", ""),
		BackupKeepDays: func() int { n, _ := strconv.Atoi(env("BACKUP_KEEP_DAYS", "14")); return n }(),
		// mib's local generation manifests, so editors see takes made but not imported yet.
		GenerationDir: env("GENERATION_DIR", "../generation"),
		RPID:          env("RP_ID", "localhost"),
		RPName:        env("RP_NAME", "Music Intelligence"),
		Origins:       strings.Split(env("ORIGINS", "http://localhost:5173"), ","),
		CookieSecure:  env("COOKIE_SECURE", "false") == "true",
		Social: map[string]server.ProviderKeys{
			"github":  {ClientID: os.Getenv("GITHUB_CLIENT_ID"), ClientSecret: os.Getenv("GITHUB_CLIENT_SECRET")},
			"google":  {ClientID: os.Getenv("GOOGLE_CLIENT_ID"), ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET")},
			"spotify": {ClientID: os.Getenv("SPOTIFY_CLIENT_ID"), ClientSecret: os.Getenv("SPOTIFY_CLIENT_SECRET")},
		},
		SessionTTL: 30 * 24 * time.Hour,
		// Rate votes in the background (JOBS=false leaves the queue to another process).
		Jobs:      env("JOBS", "true") == "true",
		PublicURL: os.Getenv("PUBLIC_URL"),
		// The chat's Discord bridge: off without a token.
		DiscordToken:  os.Getenv("DISCORD_BOT_TOKEN"),
		DiscordBridge: os.Getenv("DISCORD_BRIDGE"),
		// News drafts from posted links: off without a key.
		AnthropicKey:   os.Getenv("ANTHROPIC_API_KEY"),
		NewsDraftVotes: atoi(os.Getenv("NEWS_DRAFT_VOTES")),
		// News alerts and social posts: each off without its setting.
		DiscordAlertUser:   os.Getenv("DISCORD_ALERT_USER"),
		TypefullyKey:       os.Getenv("TYPEFULLY_API_KEY"),
		TypefullySet:       int64(atoi(os.Getenv("TYPEFULLY_SOCIAL_SET"))),
		TypefullyPlatforms: strings.Fields(strings.ReplaceAll(os.Getenv("TYPEFULLY_PLATFORMS"), ",", " ")),
		ExportsDir:         exportsDir(),
		OriginalsDir:       originalsDir(),
		WebSeedKBps:        int64(atoi(env("TORRENT_WEB_KBPS", "20000"))),
	}
	// The open data's files and their torrent, made by a process of its own. On where
	// the site has a public address, unless EXPORTS says otherwise.
	if on := os.Getenv("EXPORTS"); on == "true" || (on == "" && cfg.PublicURL != "") {
		cfg.Exports = exports.NewSupervisor(log.With("part", "exports"))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv, err := server.New(ctx, cfg, log)
	if err != nil {
		log.Error("startup failed", "err", err)
		os.Exit(1)
	}
	defer srv.Close()

	httpSrv := &http.Server{Addr: cfg.Listen, Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutdown)
	}()
	log.Info("api listening", "addr", cfg.Listen, "rp_id", cfg.RPID, "origins", cfg.Origins)
	if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("server failed", "err", err)
		os.Exit(1)
	}
}

// exportsDir: EXPORTS_DIR, or exports beside the media folder.
func exportsDir() string {
	return env("EXPORTS_DIR", filepath.Join(filepath.Dir(filepath.Clean(env("MEDIA_DIR", "../.data/media"))), "exports"))
}

// originalsDir: ORIGINALS_DIR, or the generation folder.
func originalsDir() string { return env("ORIGINALS_DIR", env("GENERATION_DIR", "../generation")) }

// runExports is the worker process the API starts as `<program> exports`. It ends when its stdin closes.
func runExports(log *slog.Logger) {
	cfg := exports.Config{
		Dir: exportsDir(), MediaDir: env("MEDIA_DIR", "../.data/media"), OriginalsDir: originalsDir(),
		DatabaseURL: env("DATABASE_URL", "postgres://mib@localhost:54329/mib?sslmode=disable"),
		PublicURL:   os.Getenv("PUBLIC_URL"),
		Torrent:     env("TORRENT", exports.TorrentOn),
		Port:        atoi(env("TORRENT_PORT", "26900")),
		Trackers:    exports.DefaultTrackers,
		UploadKBps:  int64(atoi(env("TORRENT_UPLOAD_KBPS", "5000"))),
		Catalog:     server.PublicCatalog,
	}
	if t := os.Getenv("TORRENT_TRACKERS"); t != "" {
		cfg.Trackers = strings.Fields(strings.ReplaceAll(t, ",", " "))
	}
	fail := func(err error) {
		log.Error("exports worker failed", "err", err)
		os.Exit(1)
	}
	if !slices.Contains([]string{exports.TorrentOn, exports.TorrentLocal, exports.TorrentOff}, cfg.Torrent) {
		fail(errors.New("TORRENT must be on, local or off"))
	}
	if cfg.Port < 1024 || cfg.Port+exports.TorrentPorts > 65535 {
		fail(errors.New("TORRENT_PORT is out of range"))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := exports.Run(ctx, cfg, os.Stdin, log); err != nil {
		fail(err)
	}
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// atoi: a number from the environment, or 0.
func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
