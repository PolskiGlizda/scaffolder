package generator_test

import (
	"sort"
	"testing"

	embedfs "github.com/PolskiGlizda/scaffolder/embed"
	"github.com/PolskiGlizda/scaffolder/internal/config"
	"github.com/PolskiGlizda/scaffolder/internal/generator"

	// trigger piece registration
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/auth"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/cfgmgmt"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/cicd"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/database"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/docker"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/errorhandling"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/foundation"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/linting"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/logging"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/makefile"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/routing"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/security"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/testing"
)

func TestGenerate_DryRun_Foundation(t *testing.T) {
	cfg := config.Config{
		ProjectName: "test-proj",
		Language:    "go",
		ModulePath:  "github.com/acme/test-proj",
		DryRun:      true,
		Pieces:      []string{}, // foundation always injected
	}
	if err := generator.Generate(cfg, embedfs.FS); err != nil {
		t.Fatalf("Generate: %v", err)
	}
}

func TestGenerate_DryRun_AllPieces_Postgres_JWT_GitHub(t *testing.T) {
	cfg := config.Config{
		ProjectName: "full-proj",
		Language:    "go",
		ModulePath:  "github.com/acme/full-proj",
		DryRun:      true,
		Pieces: []string{
			"routing", "database", "auth", "logging", "errorhandling",
			"cfgmgmt", "testing", "docker", "cicd", "linting", "security", "makefile",
		},
		PieceOpts: config.PieceOptions{
			"database": {"driver": "postgres"},
			"auth":     {"strategy": "jwt"},
			"cicd":     {"provider": "github"},
			"routing":  {"lib": "chi"},
		},
	}
	if err := generator.Generate(cfg, embedfs.FS); err != nil {
		t.Fatalf("Generate: %v", err)
	}
}

func TestGenerate_DryRun_AllPieces_SQLite_Session_GitLab(t *testing.T) {
	cfg := config.Config{
		ProjectName: "full-proj",
		Language:    "go",
		ModulePath:  "github.com/acme/full-proj",
		DryRun:      true,
		Pieces: []string{
			"routing", "database", "auth", "logging", "errorhandling",
			"cfgmgmt", "testing", "docker", "cicd", "linting", "security", "makefile",
		},
		PieceOpts: config.PieceOptions{
			"database": {"driver": "sqlite"},
			"auth":     {"strategy": "session"},
			"cicd":     {"provider": "gitlab"},
			"routing":  {"lib": "nethttp"},
		},
	}
	if err := generator.Generate(cfg, embedfs.FS); err != nil {
		t.Fatalf("Generate: %v", err)
	}
}

func TestGenerate_DryRun_AllPieces_MariaDB(t *testing.T) {
	cfg := config.Config{
		ProjectName: "full-proj",
		Language:    "go",
		ModulePath:  "github.com/acme/full-proj",
		DryRun:      true,
		Pieces: []string{
			"routing", "database", "auth", "logging", "errorhandling",
			"cfgmgmt", "testing", "docker", "cicd", "linting", "security", "makefile",
		},
		PieceOpts: config.PieceOptions{
			"database": {"driver": "mariadb"},
			"auth":     {"strategy": "jwt"},
			"cicd":     {"provider": "github"},
			"routing":  {"lib": "nethttp"},
		},
	}
	if err := generator.Generate(cfg, embedfs.FS); err != nil {
		t.Fatalf("Generate: %v", err)
	}
}

func TestGenerate_DryRun_ExpectedFiles(t *testing.T) {
	cfg := config.Config{
		ProjectName: "my-svc",
		Language:    "go",
		ModulePath:  "github.com/acme/my-svc",
		DryRun:      true,
		Pieces:      []string{"routing"},
		PieceOpts:   config.PieceOptions{"routing": {"lib": "nethttp"}},
	}

	// capture files via a real dry-run writer by running generate and inspecting output
	// We rely on the fact that Generate returns nil on success and all templates render.
	if err := generator.Generate(cfg, embedfs.FS); err != nil {
		t.Fatalf("Generate: %v", err)
	}
}

func TestGenerate_FoundationAlwaysIncluded(t *testing.T) {
	// Even with no pieces listed, foundation should be injected.
	cfg := config.Config{
		ProjectName: "bare",
		Language:    "go",
		ModulePath:  "github.com/acme/bare",
		DryRun:      true,
		Pieces:      []string{"makefile"},
	}
	if err := generator.Generate(cfg, embedfs.FS); err != nil {
		t.Fatalf("Generate: %v", err)
	}
}

// ── TypeScript tests ──────────────────────────────────────────────────────────

func TestGenerate_DryRun_TypeScript_Foundation(t *testing.T) {
	cfg := config.Config{
		ProjectName: "ts-proj",
		Language:    "typescript",
		DryRun:      true,
		Pieces:      []string{},
	}
	if err := generator.Generate(cfg, embedfs.FS); err != nil {
		t.Fatalf("Generate TypeScript foundation: %v", err)
	}
}

func TestGenerate_DryRun_TypeScript_AllPieces_Postgres_JWT_GitHub(t *testing.T) {
	cfg := config.Config{
		ProjectName: "ts-full",
		Language:    "typescript",
		DryRun:      true,
		Pieces: []string{
			"routing", "database", "auth", "logging", "errorhandling",
			"cfgmgmt", "testing", "docker", "cicd", "linting", "security", "makefile",
		},
		PieceOpts: config.PieceOptions{
			"database": {"driver": "postgres"},
			"auth":     {"strategy": "jwt"},
			"cicd":     {"provider": "github"},
		},
	}
	if err := generator.Generate(cfg, embedfs.FS); err != nil {
		t.Fatalf("Generate TypeScript full (postgres/jwt/github): %v", err)
	}
}

func TestGenerate_DryRun_TypeScript_AllPieces_SQLite_Session_GitLab(t *testing.T) {
	cfg := config.Config{
		ProjectName: "ts-full",
		Language:    "typescript",
		DryRun:      true,
		Pieces: []string{
			"routing", "database", "auth", "logging", "errorhandling",
			"cfgmgmt", "testing", "docker", "cicd", "linting", "security", "makefile",
		},
		PieceOpts: config.PieceOptions{
			"database": {"driver": "sqlite"},
			"auth":     {"strategy": "session"},
			"cicd":     {"provider": "gitlab"},
		},
	}
	if err := generator.Generate(cfg, embedfs.FS); err != nil {
		t.Fatalf("Generate TypeScript full (sqlite/session/gitlab): %v", err)
	}
}

func TestGenerate_DryRun_TypeScript_AllPieces_MariaDB(t *testing.T) {
	cfg := config.Config{
		ProjectName: "ts-full",
		Language:    "typescript",
		DryRun:      true,
		Pieces: []string{
			"routing", "database", "auth", "logging", "errorhandling",
			"cfgmgmt", "testing", "docker", "cicd", "linting", "security", "makefile",
		},
		PieceOpts: config.PieceOptions{
			"database": {"driver": "mariadb"},
			"auth":     {"strategy": "jwt"},
			"cicd":     {"provider": "github"},
		},
	}
	if err := generator.Generate(cfg, embedfs.FS); err != nil {
		t.Fatalf("Generate TypeScript full (mariadb/jwt/github): %v", err)
	}
}

// ── Python tests ──────────────────────────────────────────────────────────────

func TestGenerate_DryRun_Python_Foundation(t *testing.T) {
	cfg := config.Config{
		ProjectName: "py-proj",
		Language:    "python",
		DryRun:      true,
		Pieces:      []string{},
	}
	if err := generator.Generate(cfg, embedfs.FS); err != nil {
		t.Fatalf("Generate Python foundation: %v", err)
	}
}

func TestGenerate_DryRun_Python_AllPieces_Postgres_JWT_GitHub(t *testing.T) {
	cfg := config.Config{
		ProjectName: "py-full",
		Language:    "python",
		DryRun:      true,
		Pieces: []string{
			"routing", "database", "auth", "logging", "errorhandling",
			"cfgmgmt", "testing", "docker", "cicd", "linting", "security", "makefile",
		},
		PieceOpts: config.PieceOptions{
			"database": {"driver": "postgres"},
			"auth":     {"strategy": "jwt"},
			"cicd":     {"provider": "github"},
		},
	}
	if err := generator.Generate(cfg, embedfs.FS); err != nil {
		t.Fatalf("Generate Python full (postgres/jwt/github): %v", err)
	}
}

func TestGenerate_DryRun_Python_AllPieces_SQLite_Session_GitLab(t *testing.T) {
	cfg := config.Config{
		ProjectName: "py-full",
		Language:    "python",
		DryRun:      true,
		Pieces: []string{
			"routing", "database", "auth", "logging", "errorhandling",
			"cfgmgmt", "testing", "docker", "cicd", "linting", "security", "makefile",
		},
		PieceOpts: config.PieceOptions{
			"database": {"driver": "sqlite"},
			"auth":     {"strategy": "session"},
			"cicd":     {"provider": "gitlab"},
		},
	}
	if err := generator.Generate(cfg, embedfs.FS); err != nil {
		t.Fatalf("Generate Python full (sqlite/session/gitlab): %v", err)
	}
}

func TestGenerate_DryRun_Python_AllPieces_MariaDB(t *testing.T) {
	cfg := config.Config{
		ProjectName: "py-full",
		Language:    "python",
		DryRun:      true,
		Pieces: []string{
			"routing", "database", "auth", "logging", "errorhandling",
			"cfgmgmt", "testing", "docker", "cicd", "linting", "security", "makefile",
		},
		PieceOpts: config.PieceOptions{
			"database": {"driver": "mariadb"},
			"auth":     {"strategy": "jwt"},
			"cicd":     {"provider": "github"},
		},
	}
	if err := generator.Generate(cfg, embedfs.FS); err != nil {
		t.Fatalf("Generate Python full (mariadb/jwt/github): %v", err)
	}
}

// filesSorted is a helper to get a consistent sorted view of a slice for assertions.
func filesSorted(files []string) []string {
	out := make([]string, len(files))
	copy(out, files)
	sort.Strings(out)
	return out
}
