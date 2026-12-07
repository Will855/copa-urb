package main

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/copaurb/futsalpro/backend/migrations"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/jackc/pgx/v5/stdlib" // driver pgx estandar para golang-migrate
)

// newMigrator construye el migrador sobre las migraciones embebidas.
func newMigrator(databaseURL string) (*migrate.Migrate, error) {
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return nil, fmt.Errorf("migrate: no se pudieron leer las migraciones: %w", err)
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("migrate: no se pudo abrir la base: %w", err)
	}

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate: no se pudo crear el driver: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", src, "postgres", driver)
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate: no se pudo crear el migrador: %w", err)
	}
	return m, nil
}

// migrateUp aplica todas las migraciones pendientes.
func migrateUp(ctx context.Context, databaseURL string) error {
	m, err := newMigrator(databaseURL)
	if err != nil {
		return err
	}
	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migrate: fallo al aplicar migraciones: %w", err)
	}
	fmt.Println("migraciones aplicadas correctamente")
	return nil
}

// migrateDown revierte la ultima migracion aplicada.
func migrateDown(ctx context.Context, databaseURL string) error {
	m, err := newMigrator(databaseURL)
	if err != nil {
		return err
	}
	defer m.Close()

	if err := m.Steps(-1); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migrate: fallo al revertir migracion: %w", err)
	}
	fmt.Println("migracion revertida correctamente")
	return nil
}

// migrateVersion muestra la version de migracion aplicada.
func migrateVersion(ctx context.Context, databaseURL string) error {
	m, err := newMigrator(databaseURL)
	if err != nil {
		return err
	}
	defer m.Close()

	version, dirty, err := m.Version()
	if err != nil {
		if err == migrate.ErrNilVersion {
			fmt.Println("no hay migraciones aplicadas")
			return nil
		}
		return fmt.Errorf("migrate: no se pudo leer la version: %w", err)
	}
	fmt.Printf("version=%d dirty=%v\n", version, dirty)
	return nil
}
