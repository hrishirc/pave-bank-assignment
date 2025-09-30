package migrations

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"path/filepath"
	"sort"
	"strings"
)

// Migration represents a database migration
type Migration struct {
	Version string
	Path    string
}

// MigrationConfig holds configuration for migrations
type MigrationConfig struct {
	DriverName    string
	DataSource    string
	MigrationsDir string
}

// RunMigrations executes all unapplied migrations
func RunMigrations(db *sql.DB, config *MigrationConfig) error {
	if config == nil {
		return fmt.Errorf("migration config cannot be nil")
	}

	// Ensure migrations table exists
	if err := createMigrationsTable(db); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	// Get list of migration files
	migrations, err := listMigrationFiles(config.MigrationsDir)
	if err != nil {
		return fmt.Errorf("failed to list migration files: %w", err)
	}

	// Get applied migrations
	applied, err := getAppliedMigrations(db)
	if err != nil {
		return fmt.Errorf("failed to get applied migrations: %w", err)
	}

	appliedMap := make(map[string]bool)
	for _, version := range applied {
		appliedMap[version] = true
	}

	// Apply pending migrations
	for _, migration := range migrations {
		if appliedMap[migration.Version] {
			continue // Already applied
		}

		fmt.Printf("Applying migration %s...\n", migration.Version)

		// Read migration file
		content, err := ioutil.ReadFile(migration.Path)
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", migration.Path, err)
		}

		// Execute migration
		if err := executeMigration(db, string(content)); err != nil {
			return fmt.Errorf("failed to execute migration %s: %w", migration.Version, err)
		}

		// Record as applied
		if err := recordMigrationApplied(db, migration.Version); err != nil {
			return fmt.Errorf("failed to record migration %s as applied: %w", migration.Version, err)
		}

		fmt.Printf("Migration %s applied successfully\n", migration.Version)
	}

	return nil
}

// listMigrationFiles returns migrations sorted by version
func listMigrationFiles(dir string) ([]Migration, error) {
	files, err := ioutil.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var migrations []Migration
	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".sql") {
			continue
		}

		// Extract version from filename (e.g., "001_create_bills_table.sql" -> "001")
		version := strings.Split(file.Name(), "_")[0]

		migrations = append(migrations, Migration{
			Version: version,
			Path:    filepath.Join(dir, file.Name()),
		})
	}

	// Sort by version
	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	return migrations, nil
}

// createMigrationsTable creates the table to track applied migrations
func createMigrationsTable(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT PRIMARY KEY,
		applied_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err := db.Exec(query)
	return err
}

// getAppliedMigrations returns list of applied migration versions
func getAppliedMigrations(db *sql.DB) ([]string, error) {
	rows, err := db.Query("SELECT version FROM schema_migrations ORDER BY version")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var versions []string
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return nil, err
		}
		versions = append(versions, version)
	}

	return versions, rows.Err()
}

// executeMigration executes the SQL content of a migration
func executeMigration(db *sql.DB, sql string) error {
	// Split SQL by semicolon to handle multiple statements
	statements := strings.Split(sql, ";")

	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}

		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}

	return nil
}

// recordMigrationApplied records that a migration has been applied
func recordMigrationApplied(db *sql.DB, version string) error {
	_, err := db.Exec("INSERT INTO schema_migrations (version) VALUES (?)", version)
	return err
}
