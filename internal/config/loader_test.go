package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/PolskiGlizda/scaffolder/internal/config"
)

const yamlFixture = `
name: test-app
language: go
module: github.com/acme/test-app
pieces:
  - routing
  - database
options:
  database:
    driver: postgres
  auth:
    strategy: jwt
`

// yamlFlatFixture uses the flat top-level format from the requirements doc.
const yamlFlatFixture = `
name: test-app
language: go
module: github.com/acme/test-app
pieces:
  - routing
  - database
database:
  driver: postgres
auth:
  strategy: jwt
`

const jsonFixture = `{
  "name": "test-app",
  "language": "go",
  "module": "github.com/acme/test-app",
  "pieces": ["routing", "database"],
  "options": {
    "database": {"driver": "postgres"}
  }
}`

const xmlFixture = `<?xml version="1.0"?>
<config>
  <name>test-app</name>
  <language>go</language>
  <module>github.com/acme/test-app</module>
  <pieces>
    <piece>routing</piece>
    <piece>database</piece>
  </pieces>
  <database>
    <driver>postgres</driver>
  </database>
</config>`

func writeTemp(t *testing.T, ext, content string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "cfg*"+ext)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(content)
	f.Close()
	return f.Name()
}

func TestLoadConfigFile_YAML(t *testing.T) {
	path := writeTemp(t, ".yaml", yamlFixture)
	cfg, err := config.LoadConfigFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertConfig(t, cfg)
}

func TestLoadConfigFile_JSON(t *testing.T) {
	path := writeTemp(t, ".json", jsonFixture)
	cfg, err := config.LoadConfigFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.ProjectName != "test-app" {
		t.Errorf("name: got %q", cfg.ProjectName)
	}
	if cfg.PieceOpts.PieceOpt("database", "driver") != "postgres" {
		t.Error("database driver not parsed from JSON")
	}
}

func TestLoadConfigFile_XML(t *testing.T) {
	path := writeTemp(t, ".xml", xmlFixture)
	cfg, err := config.LoadConfigFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.ProjectName != "test-app" {
		t.Errorf("name: got %q", cfg.ProjectName)
	}
	if cfg.ModulePath != "github.com/acme/test-app" {
		t.Errorf("module: got %q", cfg.ModulePath)
	}
	if cfg.PieceOpts.PieceOpt("database", "driver") != "postgres" {
		t.Error("database driver not parsed from XML")
	}
	if len(cfg.Pieces) != 2 {
		t.Errorf("pieces: got %d, want 2", len(cfg.Pieces))
	}
}

func TestLoadConfigFile_ContentSniff_YAML(t *testing.T) {
	// file with no extension but YAML content
	f, err := os.CreateTemp(t.TempDir(), "cfg")
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(yamlFixture)
	f.Close()
	cfg, err := config.LoadConfigFile(f.Name())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.ProjectName != "test-app" {
		t.Errorf("content-sniff YAML: name got %q", cfg.ProjectName)
	}
}

func TestLoadConfigFile_YAML_FlatFormat(t *testing.T) {
	path := writeTemp(t, ".yaml", yamlFlatFixture)
	cfg, err := config.LoadConfigFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.ProjectName != "test-app" {
		t.Errorf("name: got %q", cfg.ProjectName)
	}
	if cfg.PieceOpts.PieceOpt("database", "driver") != "postgres" {
		t.Errorf("database.driver from flat YAML: got %q", cfg.PieceOpts.PieceOpt("database", "driver"))
	}
	if cfg.PieceOpts.PieceOpt("auth", "strategy") != "jwt" {
		t.Errorf("auth.strategy from flat YAML: got %q", cfg.PieceOpts.PieceOpt("auth", "strategy"))
	}
}

func TestLoadConfigFile_ContentSniff_JSON(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "cfg")
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(jsonFixture)
	f.Close()
	cfg, err := config.LoadConfigFile(f.Name())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.ProjectName != "test-app" {
		t.Errorf("content-sniff JSON: name got %q", cfg.ProjectName)
	}
}

func TestFlagsToConfig(t *testing.T) {
	set := map[string]string{
		"name":     "proj",
		"language": "go",
		"module":   "github.com/acme/proj",
		"out":      "output-dir",
	}
	cfg := config.FlagsToConfig(set, true)
	if cfg.ProjectName != "proj" {
		t.Errorf("name: got %q", cfg.ProjectName)
	}
	if cfg.Language != "go" {
		t.Errorf("language: got %q", cfg.Language)
	}
	if cfg.ModulePath != "github.com/acme/proj" {
		t.Errorf("module: got %q", cfg.ModulePath)
	}
	if cfg.OutDir != "output-dir" {
		t.Errorf("out: got %q", cfg.OutDir)
	}
	if !cfg.DryRun {
		t.Error("dry-run: expected true")
	}
}

func TestLoadConfigFile_Missing(t *testing.T) {
	_, err := config.LoadConfigFile(filepath.Join(t.TempDir(), "nonexistent.yaml"))
	if err == nil {
		t.Error("expected error for missing file")
	}
}

func assertConfig(t *testing.T, cfg config.Config) {
	t.Helper()
	if cfg.ProjectName != "test-app" {
		t.Errorf("name: got %q, want %q", cfg.ProjectName, "test-app")
	}
	if cfg.Language != "go" {
		t.Errorf("language: got %q, want %q", cfg.Language, "go")
	}
	if cfg.ModulePath != "github.com/acme/test-app" {
		t.Errorf("module: got %q, want %q", cfg.ModulePath, "github.com/acme/test-app")
	}
	if len(cfg.Pieces) != 2 {
		t.Errorf("pieces: got %d, want 2", len(cfg.Pieces))
	}
	if cfg.PieceOpts.PieceOpt("database", "driver") != "postgres" {
		t.Errorf("database.driver: got %q, want %q",
			cfg.PieceOpts.PieceOpt("database", "driver"), "postgres")
	}
}
