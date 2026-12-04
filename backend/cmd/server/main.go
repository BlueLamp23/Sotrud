package main

// Точка входа для запуска из исходников: go run ./cmd/server
// Статика берётся с диска (frontend/dist), а если её нет, из вшитой копии.
// Если файла базы нет, она создаётся по вшитой схеме (database/init.sql).

import (
	"log"

	"github.com/BlueLamp23/Sotrud/backend/internal/app"
	"github.com/BlueLamp23/Sotrud/backend/internal/config"
	"github.com/BlueLamp23/Sotrud/backend/internal/seed"
	"github.com/BlueLamp23/Sotrud/backend/internal/web"
)

func main() {
	cfg := config.Load()
	log.Printf("Config: DB=%s, Port=%s, Export=%s, Static=%s",
		cfg.DBPath, cfg.Port, cfg.ExportDir, cfg.StaticDir)

	if created, err := seed.Ensure(cfg); err != nil {
		log.Fatalf("cannot create db: %v", err)
	} else if created {
		log.Println("DB created from embedded schema")
	}

	opts := app.Options{StaticDir: cfg.StaticDir}

	// Если вшитый фронтенд есть, используем его как запасной источник.
	if embedded := web.FS(); embedded != nil {
		opts.StaticFS = embedded
	}

	if err := app.Run(cfg, opts); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
