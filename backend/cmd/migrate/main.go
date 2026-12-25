package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/datebite/backend/internal/config"
	"github.com/datebite/backend/internal/platform/database"
)

func main() {
	direction := flag.String("dir", "up", "migration direction: up or down")
	migrationsDir := flag.String("path", "db/migrations", "path to SQL migrations folder")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config error: %v\n", err)
		os.Exit(1)
	}
	if cfg.DatabaseURL == "" {
		fmt.Fprintln(os.Stderr, "DATABASE_URL is required to run migrations")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect db error: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create schema_migrations error: %v\n", err)
		os.Exit(1)
	}

	suffix := ".up.sql"
	if *direction == "down" {
		suffix = ".down.sql"
	}

	entries, err := os.ReadDir(*migrationsDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read migrations dir error: %v\n", err)
		os.Exit(1)
	}

	var files []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), suffix) {
			files = append(files, entry.Name())
		}
	}
	sort.Strings(files)
	if *direction == "down" {
		for i, j := 0, len(files)-1; i < j; i, j = i+1, j-1 {
			files[i], files[j] = files[j], files[i]
		}
	}

	for _, name := range files {
		version := strings.TrimSuffix(name, suffix)
		var exists bool
		err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)`, version).Scan(&exists)
		if err != nil {
			fmt.Fprintf(os.Stderr, "check migration %s error: %v\n", version, err)
			os.Exit(1)
		}

		if *direction == "up" && exists {
			fmt.Printf("skipping %s (already applied)\n", version)
			continue
		}
		if *direction == "down" && !exists {
			fmt.Printf("skipping %s (not applied)\n", version)
			continue
		}

		sqlBytes, err := os.ReadFile(filepath.Join(*migrationsDir, name))
		if err != nil {
			fmt.Fprintf(os.Stderr, "read file %s error: %v\n", name, err)
			os.Exit(1)
		}

		tx, err := pool.Begin(ctx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "begin tx error: %v\n", err)
			os.Exit(1)
		}

		if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
			_ = tx.Rollback(ctx)
			fmt.Fprintf(os.Stderr, "exec migration %s error: %v\n", name, err)
			os.Exit(1)
		}

		if *direction == "up" {
			_, err = tx.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, version)
		} else {
			_, err = tx.Exec(ctx, `DELETE FROM schema_migrations WHERE version = $1`, version)
		}
		if err != nil {
			_ = tx.Rollback(ctx)
			fmt.Fprintf(os.Stderr, "update schema_migrations %s error: %v\n", version, err)
			os.Exit(1)
		}

		if err := tx.Commit(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "commit migration %s error: %v\n", version, err)
			os.Exit(1)
		}
		fmt.Printf("applied %s (%s)\n", version, *direction)
	}
}
