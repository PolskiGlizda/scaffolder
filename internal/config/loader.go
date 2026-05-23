package config

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// FlagsToConfig builds a Config from explicitly-set cobra flag values.
// Only fields passed in the map are populated (callers use cobra's Changed() to filter).
func FlagsToConfig(set map[string]string, dryRun bool) Config {
	return Config{
		DryRun:         dryRun,
		ProjectName:    set["name"],
		Language:       set["language"],
		ModulePath:     set["module"],
		OutDir:         set["out"],
		TemplateSource: set["template"],
	}
}

// LoadConfigFile parses a JSON, YAML, or XML config file into a Config.
func LoadConfigFile(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("reading config file: %w", err)
	}

	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".json":
		return parseJSON(data)
	case ".yaml", ".yml":
		return parseYAML(data)
	case ".xml":
		return parseXML(data)
	default:
		// content sniff: first non-whitespace char
		trimmed := strings.TrimSpace(string(data))
		if strings.HasPrefix(trimmed, "{") {
			return parseJSON(data)
		}
		if strings.HasPrefix(trimmed, "<") {
			return parseXML(data)
		}
		return parseYAML(data)
	}
}

func parseJSON(data []byte) (Config, error) {
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parsing JSON config: %w", err)
	}
	return cfg, nil
}

// yamlConfig supports both the nested options: format and the flat format where
// piece options (database:, auth:, etc.) appear as top-level YAML keys.
type yamlConfig struct {
	Name     string       `yaml:"name"`
	Language string       `yaml:"language"`
	Module   string       `yaml:"module"`
	Pieces   []string     `yaml:"pieces"`
	Options  PieceOptions `yaml:"options"`
	Out      string       `yaml:"out"`
	DryRun   bool         `yaml:"dry_run"`
	Template string       `yaml:"template"`
	// flat format — piece-specific options at top level (matches requirements example)
	Database struct{ Driver   string `yaml:"driver"`   } `yaml:"database"`
	Auth     struct{ Strategy string `yaml:"strategy"` } `yaml:"auth"`
	CI       struct{ Provider string `yaml:"provider"` } `yaml:"ci"`
	Routing  struct{ Lib      string `yaml:"lib"`      } `yaml:"routing"`
}

func parseYAML(data []byte) (Config, error) {
	var y yamlConfig
	if err := yaml.Unmarshal(data, &y); err != nil {
		return Config{}, fmt.Errorf("parsing YAML config: %w", err)
	}

	cfg := Config{
		ProjectName:    y.Name,
		Language:       y.Language,
		ModulePath:     y.Module,
		Pieces:         y.Pieces,
		PieceOpts:      y.Options,
		OutDir:         y.Out,
		DryRun:         y.DryRun,
		TemplateSource: y.Template,
	}

	// merge flat top-level piece keys into PieceOpts (nested options: takes precedence)
	if cfg.PieceOpts == nil {
		cfg.PieceOpts = PieceOptions{}
	}
	if y.Database.Driver != "" && cfg.PieceOpts.PieceOpt("database", "driver") == "" {
		cfg.PieceOpts["database"] = map[string]string{"driver": y.Database.Driver}
	}
	if y.Auth.Strategy != "" && cfg.PieceOpts.PieceOpt("auth", "strategy") == "" {
		cfg.PieceOpts["auth"] = map[string]string{"strategy": y.Auth.Strategy}
	}
	if y.CI.Provider != "" && cfg.PieceOpts.PieceOpt("cicd", "provider") == "" {
		cfg.PieceOpts["cicd"] = map[string]string{"provider": y.CI.Provider}
	}
	if y.Routing.Lib != "" && cfg.PieceOpts.PieceOpt("routing", "lib") == "" {
		cfg.PieceOpts["routing"] = map[string]string{"lib": y.Routing.Lib}
	}
	return cfg, nil
}

// xmlConfig is a concrete type for XML unmarshaling since encoding/xml
// cannot unmarshal into map[string]map[string]string.
type xmlConfig struct {
	XMLName  xml.Name  `xml:"config"`
	Name     string    `xml:"name"`
	Language string    `xml:"language"`
	Module   string    `xml:"module"`
	Pieces   xmlPieces `xml:"pieces"`
	Out      string    `xml:"out"`
	DryRun   bool      `xml:"dry_run"`
	Template string    `xml:"template"`
	Database xmlKV     `xml:"database"`
	Auth     xmlKV     `xml:"auth"`
	CI       xmlKV     `xml:"ci"`
	Routing  xmlKV     `xml:"routing"`
}

type xmlPieces struct {
	Items []string `xml:"piece"`
}

type xmlKV struct {
	Driver   string `xml:"driver"`
	Strategy string `xml:"strategy"`
	Provider string `xml:"provider"`
	Lib      string `xml:"lib"`
}

func parseXML(data []byte) (Config, error) {
	var x xmlConfig
	if err := xml.Unmarshal(data, &x); err != nil {
		return Config{}, fmt.Errorf("parsing XML config: %w", err)
	}

	cfg := Config{
		ProjectName:    x.Name,
		Language:       x.Language,
		ModulePath:     x.Module,
		Pieces:         x.Pieces.Items,
		OutDir:         x.Out,
		DryRun:         x.DryRun,
		TemplateSource: x.Template,
		PieceOpts:      PieceOptions{},
	}
	if x.Database.Driver != "" {
		cfg.PieceOpts["database"] = map[string]string{"driver": x.Database.Driver}
	}
	if x.Auth.Strategy != "" {
		cfg.PieceOpts["auth"] = map[string]string{"strategy": x.Auth.Strategy}
	}
	if x.CI.Provider != "" {
		cfg.PieceOpts["cicd"] = map[string]string{"provider": x.CI.Provider}
	}
	if x.Routing.Lib != "" {
		cfg.PieceOpts["routing"] = map[string]string{"lib": x.Routing.Lib}
	}
	return cfg, nil
}
