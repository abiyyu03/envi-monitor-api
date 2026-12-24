package pkg

import (
	"database/sql"
	"errors"
	"fmt"

	"go-projects/envi-monitor/config"
	"go-projects/envi-monitor/migration"
	"go-projects/envi-monitor/pkg/logger"

	"github.com/golang-migrate/migrate/v4"
	pgxmigrate "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// Migrate applies the pending migrations embedded from migration/. Applied
// versions are tracked in schema_migrations and an advisory lock keeps two
// instances from migrating at once. It uses a connection of its own because
// the migrate driver closes the database it is given.
func Migrate(cfg config.PostgresConfig) error {
	db, err := sql.Open("pgx", postgresDSN(cfg))
	if err != nil {
		return fmt.Errorf("migrate: open database: %w", err)
	}

	driver, err := pgxmigrate.WithInstance(db, &pgxmigrate.Config{})
	if err != nil {
		db.Close()
		return fmt.Errorf("migrate: %w", err)
	}

	source, err := iofs.New(migration.FS, ".")
	if err != nil {
		driver.Close()
		return fmt.Errorf("migrate: read migrations: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", source, "pgx", driver)
	if err != nil {
		driver.Close()
		return fmt.Errorf("migrate: %w", err)
	}
	defer m.Close()

	from, _, err := m.Version()
	if err != nil && !errors.Is(err, migrate.ErrNilVersion) {
		return fmt.Errorf("migrate: read version: %w", err)
	}

	// a dirty version (a migration that failed halfway) also stops here, with
	// the version in the error: fix the schema by hand, then run
	// `migrate force <version>` before restarting
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrate: %w", err)
	}

	to, _, err := m.Version()
	if err != nil {
		return fmt.Errorf("migrate: read version: %w", err)
	}
	if to != from {
		logger.Info("database migrated", "from_version", from, "to_version", to)
	} else {
		logger.Info("database schema up to date", "version", to)
	}
	return nil
}
