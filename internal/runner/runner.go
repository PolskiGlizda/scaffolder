package runner

import (
	"io/fs"

	"github.com/PolskiGlizda/scaffolder/internal/config"
	"github.com/PolskiGlizda/scaffolder/internal/generator"
	"github.com/PolskiGlizda/scaffolder/internal/piece"
	"github.com/PolskiGlizda/scaffolder/internal/prompt"
	"github.com/PolskiGlizda/scaffolder/internal/tmpl"
)

// Run executes the full pipeline: merge config → prompts → validate → generate.
func Run(flagCfg config.Config, configFilePath string, baseFS fs.FS) error {
	cfg := flagCfg

	if configFilePath != "" {
		fileCfg, err := config.LoadConfigFile(configFilePath)
		if err != nil {
			return err
		}
		cfg = config.MergeConfigs(flagCfg, fileCfg)
	}

	needsPrompt := cfg.ProjectName == "" || cfg.Language == ""
	if needsPrompt {
		if err := prompt.Run(&cfg); err != nil {
			return err
		}
	}

	if err := config.ValidateConfig(cfg, piece.All()); err != nil {
		return err
	}

	templateFS := baseFS
	if cfg.TemplateSource != "" {
		remote, err := tmpl.FetchTemplateSource(cfg.TemplateSource)
		if err != nil {
			return err
		}
		templateFS = remote
	}

	return generator.Generate(cfg, templateFS)
}
