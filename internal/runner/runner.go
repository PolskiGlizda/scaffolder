package runner

import (
	"fmt"
	"io/fs"

	"github.com/PolskiGlizda/scaffolder/internal/config"
	"github.com/PolskiGlizda/scaffolder/internal/generator"
	"github.com/PolskiGlizda/scaffolder/internal/piece"
	"github.com/PolskiGlizda/scaffolder/internal/prompt"
	"github.com/PolskiGlizda/scaffolder/internal/tmpl"
	"github.com/PolskiGlizda/scaffolder/internal/ui"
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

	if err := checkLanguageSupported(cfg.Language, templateFS); err != nil {
		return err
	}

	if err := generator.Generate(cfg, templateFS); err != nil {
		return err
	}

	ui.PrintNextSteps(cfg)
	return nil
}

// checkLanguageSupported verifies that templates exist for the chosen language.
func checkLanguageSupported(lang string, fsys fs.FS) error {
	_, err := fs.Stat(fsys, fmt.Sprintf("templates/%s/foundation", lang))
	if err != nil {
		return fmt.Errorf("language %q is not yet supported: no templates found\n"+
			"Supported languages: go, typescript, python\n"+
			"Add templates under embed/templates/%s/ to enable it", lang, lang)
	}
	return nil
}
