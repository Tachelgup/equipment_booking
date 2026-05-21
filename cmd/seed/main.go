package main

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"sort"
	"time"

	"equipment-booking/internal/config"
	"equipment-booking/internal/db"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pool, err := db.NewPool(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("database connection error: %v", err)
	}
	defer pool.Close()

	seedPath := os.Getenv("SEED_PATH")
	if seedPath == "" {
		seedPath = "seed"
	}

	files, err := filepath.Glob(filepath.Join(seedPath, "*.sql"))
	if err != nil {
		log.Fatalf("seed glob error: %v", err)
	}
	sort.Strings(files)

	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			log.Fatalf("read seed file %s: %v", file, err)
		}

		if _, err := pool.Exec(ctx, string(content)); err != nil {
			log.Fatalf("execute seed file %s: %v", file, err)
		}
		log.Printf("applied %s", file)
	}
}
