package server

// The System page's Backups panel: the database backups deploy/backup.sh leaves
// in BackupDir (mib-<time>.dump.zst, made daily by the mib-backup systemd user
// timer), and that timer's next run and last result where systemd can tell.

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

type backupFile struct {
	Name  string    `json:"name"`
	Bytes int64     `json:"bytes"`
	At    time.Time `json:"at"`
}

type backupTimer struct {
	Next       *time.Time `json:"next"`
	LastRun    *time.Time `json:"lastRun"`
	LastResult string     `json:"lastResult"` // systemd's Result: success, exit-code, …; "" before the first run
}

type backupInfo struct {
	Dir      string       `json:"dir"`
	KeepDays int          `json:"keepDays"`
	Files    []backupFile `json:"files"` // newest first
	Total    int64        `json:"total"`
	Timer    *backupTimer `json:"timer"` // nil where there is no such timer (development)
}

func (s *Server) backupDir() string {
	if s.cfg.BackupDir != "" {
		return s.cfg.BackupDir
	}
	if s.cfg.MediaDir == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(filepath.Clean(s.cfg.MediaDir)), "backups")
}

func (s *Server) backups(ctx context.Context) backupInfo {
	dir := s.backupDir()
	info := backupInfo{Dir: dir, KeepDays: s.cfg.BackupKeepDays, Files: []backupFile{}}
	if info.KeepDays <= 0 {
		info.KeepDays = 14
	}
	if es, err := os.ReadDir(dir); err == nil {
		for _, e := range es {
			n := e.Name()
			if e.IsDir() || !strings.HasPrefix(n, "mib-") || !strings.HasSuffix(n, ".dump.zst") {
				continue
			}
			fi, err := e.Info()
			if err != nil {
				continue
			}
			info.Files = append(info.Files, backupFile{Name: n, Bytes: fi.Size(), At: fi.ModTime().UTC()})
			info.Total += fi.Size()
		}
	}
	slices.SortFunc(info.Files, func(a, b backupFile) int { return b.At.Compare(a.At) })
	info.Timer = backupTimerState(ctx)
	return info
}

// backupTimerState asks the user's systemd (the API runs as a user service beside the timer).
func backupTimerState(ctx context.Context) *backupTimer {
	if _, err := exec.LookPath("systemctl"); err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "systemctl", "--user", "show", "mib-backup.timer", "mib-backup.service",
		"-p", "LoadState,NextElapseUSecRealtime,Result,ExecMainExitTimestamp", "--timestamp=unix").Output()
	if err != nil {
		return nil
	}
	v := map[string]string{}
	for _, l := range strings.Split(string(out), "\n") {
		if k, x, ok := strings.Cut(l, "="); ok && x != "" {
			if _, seen := v[k]; !seen || k == "Result" || k == "ExecMainExitTimestamp" {
				v[k] = x // the service's Result and exit come after the timer's
			}
		}
	}
	if v["LoadState"] != "loaded" {
		return nil
	}
	t := &backupTimer{Next: unixStamp(v["NextElapseUSecRealtime"]), LastRun: unixStamp(v["ExecMainExitTimestamp"])}
	if t.LastRun != nil {
		t.LastResult = v["Result"]
	}
	return t
}

// unixStamp reads a systemd time: "@1734567890" (--timestamp=unix), or, for the
// properties where systemd ignores that option, "Sat 2026-12-19 03:25:16 UTC".
func unixStamp(x string) *time.Time {
	if n, err := strconv.ParseInt(strings.TrimPrefix(x, "@"), 10, 64); err == nil {
		if n <= 0 {
			return nil
		}
		t := time.Unix(n, 0).UTC()
		return &t
	}
	t, err := time.Parse("Mon 2006-01-02 15:04:05 MST", x)
	if err != nil || t.IsZero() {
		return nil
	}
	t = t.UTC()
	return &t
}
