package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestMigrationURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		dsn     string
		want    string
		wantErr bool
	}{
		{name: "postgres", dsn: "postgres://user:pass@localhost/db", want: "pgx5://user:pass@localhost/db"},
		{name: "postgresql", dsn: "postgresql://user:pass@localhost/db", want: "pgx5://user:pass@localhost/db"},
		{name: "invalid scheme", dsn: "mysql://localhost/db", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got, err := migrationURL(test.dsn)
			if (err != nil) != test.wantErr {
				t.Fatalf("migrationURL() error = %v, wantErr %v", err, test.wantErr)
			}
			if got != test.want {
				t.Fatalf("migrationURL() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestMigrationFilesHaveUniquePairedVersions(t *testing.T) {
	t.Parallel()

	migrationsDir := filepath.Join("..", "..", "migrations")
	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		t.Fatalf("read migrations dir: %v", err)
	}

	ups := map[string]string{}
	downs := map[string]string{}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		parts := strings.SplitN(entry.Name(), "_", 2)
		if len(parts) != 2 {
			t.Fatalf("unexpected migration filename: %s", entry.Name())
		}
		version := parts[0]
		switch {
		case strings.HasSuffix(entry.Name(), ".up.sql"):
			if prev, exists := ups[version]; exists {
				t.Fatalf("duplicate up migration version %s: %s and %s", version, prev, entry.Name())
			}
			ups[version] = entry.Name()
		case strings.HasSuffix(entry.Name(), ".down.sql"):
			if prev, exists := downs[version]; exists {
				t.Fatalf("duplicate down migration version %s: %s and %s", version, prev, entry.Name())
			}
			downs[version] = entry.Name()
		default:
			t.Fatalf("migration file must end with .up.sql or .down.sql: %s", entry.Name())
		}
	}

	if len(ups) < 10 {
		t.Fatalf("expected at least 10 up migrations, found %d", len(ups))
	}

	versions := make([]string, 0, len(ups))
	for v := range ups {
		versions = append(versions, v)
		if _, ok := downs[v]; !ok {
			t.Errorf("up migration %s has no matching down migration", ups[v])
		}
	}
	sort.Strings(versions)
	for v := range downs {
		if _, ok := ups[v]; !ok {
			t.Errorf("down migration %s has no matching up migration", downs[v])
		}
	}
}
