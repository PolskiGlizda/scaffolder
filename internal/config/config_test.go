package config_test

import (
	"testing"

	"github.com/PolskiGlizda/scaffolder/internal/config"
)

func TestMergeConfigs_FlagsWin(t *testing.T) {
	flags := config.Config{
		ProjectName: "from-flags",
		Language:    "go",
	}
	file := config.Config{
		ProjectName: "from-file",
		Language:    "python",
		OutDir:      "output",
	}
	got := config.MergeConfigs(flags, file)

	if got.ProjectName != "from-flags" {
		t.Errorf("ProjectName: got %q, want %q", got.ProjectName, "from-flags")
	}
	if got.Language != "go" {
		t.Errorf("Language: got %q, want %q", got.Language, "go")
	}
	// OutDir not in flags, so file value should persist
	if got.OutDir != "output" {
		t.Errorf("OutDir: got %q, want %q", got.OutDir, "output")
	}
}

func TestMergeConfigs_FileFillsGaps(t *testing.T) {
	flags := config.Config{}
	file := config.Config{
		ProjectName: "my-app",
		Language:    "go",
		ModulePath:  "github.com/acme/my-app",
		Pieces:      []string{"routing", "docker"},
	}
	got := config.MergeConfigs(flags, file)

	if got.ProjectName != "my-app" {
		t.Errorf("ProjectName: got %q, want %q", got.ProjectName, "my-app")
	}
	if len(got.Pieces) != 2 {
		t.Errorf("Pieces: got %v, want 2 items", got.Pieces)
	}
	if got.ModulePath != "github.com/acme/my-app" {
		t.Errorf("ModulePath: got %q, want %q", got.ModulePath, "github.com/acme/my-app")
	}
}

func TestMergeConfigs_DryRunORed(t *testing.T) {
	flags := config.Config{DryRun: true}
	file := config.Config{ProjectName: "x", Language: "go"}
	got := config.MergeConfigs(flags, file)
	if !got.DryRun {
		t.Error("DryRun: expected true when set in flags")
	}
}

func TestMergeConfigs_PieceOpts(t *testing.T) {
	flags := config.Config{
		PieceOpts: config.PieceOptions{"database": {"driver": "sqlite"}},
	}
	file := config.Config{
		ProjectName: "app",
		Language:    "go",
		PieceOpts:   config.PieceOptions{"auth": {"strategy": "jwt"}},
	}
	got := config.MergeConfigs(flags, file)

	if got.PieceOpts.PieceOpt("database", "driver") != "sqlite" {
		t.Error("database driver from flags not preserved")
	}
	if got.PieceOpts.PieceOpt("auth", "strategy") != "jwt" {
		t.Error("auth strategy from file not preserved")
	}
}

var knownPieces = []string{
	"foundation", "routing", "database", "auth", "logging",
	"errorhandling", "cfgmgmt", "testing", "docker", "cicd",
	"linting", "security", "makefile",
}

func TestValidateConfig_Valid(t *testing.T) {
	cfg := config.Config{
		ProjectName: "my-app",
		Language:    "go",
		Pieces:      []string{"routing", "docker"},
	}
	if err := config.ValidateConfig(cfg, knownPieces); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidateConfig_MissingName(t *testing.T) {
	cfg := config.Config{Language: "go"}
	if err := config.ValidateConfig(cfg, knownPieces); err == nil {
		t.Error("expected error for missing project name")
	}
}

func TestValidateConfig_UnknownLanguage(t *testing.T) {
	cfg := config.Config{ProjectName: "x", Language: "rust"}
	if err := config.ValidateConfig(cfg, knownPieces); err == nil {
		t.Error("expected error for unknown language")
	}
}

func TestValidateConfig_UnknownPiece(t *testing.T) {
	cfg := config.Config{
		ProjectName: "x",
		Language:    "go",
		Pieces:      []string{"nonexistent"},
	}
	if err := config.ValidateConfig(cfg, knownPieces); err == nil {
		t.Error("expected error for unknown piece")
	}
}
