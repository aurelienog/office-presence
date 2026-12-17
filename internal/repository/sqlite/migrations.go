package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/aurelienog/office-presence/migrations"
)

// RunMigrations executes all embedded SQL migrations in alphabetical order.
func RunMigrations(ctx context.Context, db *sql.DB) error {
	files, err := migrations.Files.ReadDir(".")
	if err != nil {
		return fmt.Errorf("read migration files: %w", err)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration transaction: %w", err)
	}
	defer tx.Rollback()

	migrationCount := 0

	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".sql") {
			continue
		}

		script, err := migrations.Files.ReadFile(file.Name())
		if err != nil {
			return fmt.Errorf("read migration %q: %w", file.Name(), err)
		}

		if _, err := tx.ExecContext(ctx, string(script)); err != nil {
			return fmt.Errorf("execute migration %q: %w", file.Name(), err)
		}

		migrationCount++
	}

	if migrationCount == 0 {
		return fmt.Errorf("no SQL migration files found")
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migrations: %w", err)
	}

	return nil
}
