// Package main es el runner de migraciones SQL.
//
// Aplica los archivos versionados de migrations/ contra la base de datos.
//
// Uso:
//
//	go run ./cmd/migrate up     # aplica las migraciones pendientes
//	go run ./cmd/migrate down   # revierte la ultima migracion
//	go run ./cmd/migrate version # muestra la version aplicada
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/copaurb/futsalpro/backend/internal/platform/config"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "uso: migrate <up|down|version>")
		os.Exit(2)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	switch os.Args[1] {
	case "up":
		err = migrateUp(ctx, cfg.DatabaseURL)
	case "down":
		err = migrateDown(ctx, cfg.DatabaseURL)
	case "version":
		err = migrateVersion(ctx, cfg.DatabaseURL)
	default:
		fmt.Fprintln(os.Stderr, "uso: migrate <up|down|version>")
		os.Exit(2)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "migrate: %v\n", err)
		os.Exit(1)
	}
}
