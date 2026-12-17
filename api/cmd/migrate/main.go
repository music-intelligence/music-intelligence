// Command migrate applies db/migrations to DATABASE_URL.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/music-intelligence/music-intelligence-benchmark/api/internal/migrate"
)

func main() {
	dir := flag.String("dir", "../db/migrations", "migrations directory")
	flag.Parse()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, env("DATABASE_URL", "postgres://mib@localhost:54329/mib?sslmode=disable"))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(ctx)
	applied, err := migrate.Up(ctx, conn, *dir)
	for _, v := range applied {
		fmt.Println("applied", v)
	}
	if err != nil {
		log.Fatal(err)
	}
	if len(applied) == 0 {
		fmt.Println("database is up to date")
	}
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
