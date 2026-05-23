package config

import "fmt"

// PieceOptions maps piece name → option key → value (e.g. "database" → "driver" → "postgres").
type PieceOptions map[string]map[string]string

// Config is the single source of truth merged from flags, config file, and interactive prompts.
type Config struct {
	ProjectName    string       `json:"name"       yaml:"name"       xml:"name"`
	Language       string       `json:"language"   yaml:"language"   xml:"language"`
	ModulePath     string       `json:"module"     yaml:"module"     xml:"module"`
	Pieces         []string     `json:"pieces"     yaml:"pieces"     xml:"pieces"`
	PieceOpts      PieceOptions `json:"options"    yaml:"options"    xml:"-"`
	OutDir         string       `json:"out"        yaml:"out"        xml:"out"`
	DryRun         bool         `json:"dry_run"    yaml:"dry_run"    xml:"dry_run"`
	TemplateSource string       `json:"template"   yaml:"template"   xml:"template"`
}

// MergeConfigs merges flag values (higher priority) over file values.
func MergeConfigs(flags, file Config) Config {
	merged := file
	if flags.ProjectName != "" {
		merged.ProjectName = flags.ProjectName
	}
	if flags.Language != "" {
		merged.Language = flags.Language
	}
	if len(flags.Pieces) > 0 {
		merged.Pieces = flags.Pieces
	}
	if flags.OutDir != "" {
		merged.OutDir = flags.OutDir
	}
	if flags.DryRun {
		merged.DryRun = true
	}
	if flags.ModulePath != "" {
		merged.ModulePath = flags.ModulePath
	}
	if flags.TemplateSource != "" {
		merged.TemplateSource = flags.TemplateSource
	}
	if len(flags.PieceOpts) > 0 {
		if merged.PieceOpts == nil {
			merged.PieceOpts = PieceOptions{}
		}
		for piece, opts := range flags.PieceOpts {
			merged.PieceOpts[piece] = opts
		}
	}
	return merged
}

var validLanguages = map[string]bool{
	"go":         true,
	"typescript": true,
	"python":     true,
}

// ValidateConfig returns an error if the config is missing required fields or has invalid values.
func ValidateConfig(cfg Config, knownPieces []string) error {
	if cfg.ProjectName == "" {
		return fmt.Errorf("project name is required")
	}
	if cfg.Language == "" {
		return fmt.Errorf("language is required")
	}
	if !validLanguages[cfg.Language] {
		return fmt.Errorf("unknown language %q: must be one of go, typescript, python", cfg.Language)
	}
	known := make(map[string]bool, len(knownPieces))
	for _, p := range knownPieces {
		known[p] = true
	}
	for _, p := range cfg.Pieces {
		if !known[p] {
			return fmt.Errorf("unknown piece %q", p)
		}
	}
	return nil
}

// PieceOpt returns the value of an option for a piece, or "" if not set.
func (o PieceOptions) PieceOpt(piece, key string) string {
	if o == nil {
		return ""
	}
	return o[piece][key]
}
