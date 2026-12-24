package exports

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"sync"
	"time"
)

// Supervisor keeps the worker process running beside the API.
type Supervisor struct {
	log *slog.Logger
	mu  sync.Mutex
	in  io.Writer // the worker's stdin while it runs
}

func NewSupervisor(log *slog.Logger) *Supervisor { return &Supervisor{log: log} }

// Start runs this same program as `<program> exports`, again whenever it ends, until ctx does.
// Closing its stdin is how the worker learns that the API is gone, even after a crash.
func (s *Supervisor) Start(ctx context.Context) {
	wait := 5 * time.Second
	for ctx.Err() == nil {
		began := time.Now()
		err := s.once(ctx)
		if ctx.Err() != nil {
			return
		}
		if time.Since(began) > 10*time.Minute {
			wait = 5 * time.Second
		}
		s.log.Error("exports worker ended, starting it again", "err", err, "in", wait.String())
		select {
		case <-ctx.Done():
		case <-time.After(wait):
		}
		wait = min(wait*2, 10*time.Minute)
	}
}

func (s *Supervisor) once(ctx context.Context) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "exports")
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	s.set(in)
	defer s.set(nil)
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		in.Close()
		select {
		case <-done:
		case <-time.After(2 * time.Second): // the API may not start again before this ends
			_ = cmd.Process.Kill()
			<-done
		}
		return ctx.Err()
	}
}

func (s *Supervisor) set(w io.Writer) {
	s.mu.Lock()
	s.in = w
	s.mu.Unlock()
}

// RunNow asks the worker for a run now.
func (s *Supervisor) RunNow() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.in == nil {
		return errors.New("the exports worker is not running")
	}
	_, err := io.WriteString(s.in, "run\n")
	return err
}
