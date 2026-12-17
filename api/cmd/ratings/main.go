// Command ratings recomputes leaderboards now: every experiment and family, or
// one experiment (and its family). The API also does this by itself after votes.
//
//	ratings [experiment]
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/music-intelligence/music-intelligence-benchmark/api/internal/ratings"
)

func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://mib@localhost:54329/mib?sslmode=disable"
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		fail(err)
	}
	defer db.Close()
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if len(os.Args) > 1 {
		_, err = ratings.Experiment(ctx, db, log, os.Args[1], true)
	} else {
		err = ratings.All(ctx, db, log)
	}
	if err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
