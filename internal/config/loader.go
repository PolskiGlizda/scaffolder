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
	cfg := Config{DryRun: dryRun}
	cfg.ProjectName = set["name"]
	cfg.Language = set["language"]
	cfg.OutDir = set["out"]
	cfg.TemplateSource = set["template"]
	return cfg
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

func parseYAML(data []byte) (Config, error) {
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parsing YAML config: %w", err)
	}
	return cfg, nil
}

// xmlConfig is a concrete type for XML unmarshaling since encoding/xml
// cannot unmarshal into map[string]map[string]string.
type xmlConfig struct {
	XMLName  xml.Name   `xml:"config"`
	Name     string     `xml:"name"`
	Language string     `xml:"language"`
	Pieces   xmlPieces  `xml:"pieces"`
	Out      string     `xml:"out"`
	DryRun   bool       `xml:"dry_run"`
	Template string     `xml:"template"`
	Database xmlKV      `xml:"database"`
	Auth     xmlKV      `xml:"auth"`
	CI       xmlKV      `xml:"ci"`
	Routing  xmlKV      `xml:"routing"`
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
