package database

import (
	"log"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	"crud-api/internal/config"
)

// RunMigrations executes database migrations
func RunMigrations(cfg *config.Config) error {
	m, err := migrate.New(
		"file://migrations",
		GetDSN(cfg),
	)
	if err != nil {
		return err
	}

	if err := m.Up(); err != nil {
		if err == migrate.ErrNoChange {
			log.Println("No migrations to apply")
			return nil
		}
		return err
	}

	log.Println("Migrations applied successfully")
	return nil
}
