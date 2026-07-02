package config

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	"github.com/golang-migrate/migrate/v4/database/postgres"
)

type DB struct {
	DBConnection *sql.DB
}

var migrationDirs = []string{
	"users",
	"refresh_tokens",
}

const defaultConnMaxIdleTime = 30 * time.Second
const defaultMaxOpenConns = 20
const defaultMaxIdleConns = 20
const defaultDBTimeout = 5 * time.Second

func NewDB(databaseLink, dbDriver string) (*DB, error) {
	dbConnection, err := sql.Open(dbDriver, databaseLink)
	if err != nil {
		return nil, err
	}

	dbConnection.SetConnMaxIdleTime(defaultConnMaxIdleTime)
	dbConnection.SetMaxOpenConns(defaultMaxOpenConns)
	dbConnection.SetMaxIdleConns(defaultMaxIdleConns)

	ctx, cancel := context.WithTimeout(context.Background(), defaultDBTimeout)
	defer cancel()

	if err = dbConnection.PingContext(ctx); err != nil {
		return nil, err
	}

	wd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("failed to get working directory: %w", err)
	}

	cmd := os.Args[len(os.Args)-1]

	for _, dirName := range migrationDirs {
		migrationsPath := filepath.Join(wd, "migrations", dirName)

		if _, err = os.Stat(migrationsPath); os.IsNotExist(err) {
			log.Printf("migrations directory not found, skipping: %s", migrationsPath)
			continue
		}
		var migrateDriver database.Driver
		migrateDriver, err = postgres.WithInstance(dbConnection, &postgres.Config{
			MigrationsTable: fmt.Sprintf("%s_migrations", dirName),
		})
		if err != nil {
			return nil, fmt.Errorf("failed to create driver for %s: %w", dirName, err)
		}
		var m *migrate.Migrate
		m, err = migrate.NewWithDatabaseInstance(
			fmt.Sprintf("file://%s", migrationsPath),
			"postgres",
			migrateDriver,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create migrate instance for %s: %w", dirName, err)
		}

		switch cmd {
		case "up":
			if err = m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
				return nil, fmt.Errorf("migration up failed for %s: %w", dirName, err)
			}
			log.Printf("Migration up completed for %s\n", dirName)
		case "down":
			if err = m.Down(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
				return nil, fmt.Errorf("migration down failed for %s: %w", dirName, err)
			}
			log.Printf("Migration down completed for %s\n", dirName)
		}
	}

	return &DB{
		DBConnection: dbConnection,
	}, nil
}

func (db *DB) Close() error {
	return db.DBConnection.Close()
}
