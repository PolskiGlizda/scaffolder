package linting

import (
	"fmt"

	"github.com/PolskiGlizda/scaffolder/internal/piece"
)

func init() { piece.Register(&Linting{}) }

type Linting struct{}

func (l *Linting) Name() string { return "linting" }

func (l *Linting) Files(ctx piece.Context) []piece.FileSpec {
	base := fmt.Sprintf("templates/%s/linting", ctx.Config.Language)
	return []piece.FileSpec{
		{TemplatePath: base + "/linter.tmpl", OutputPath: linterConfig(ctx.Config.Language)},
		{TemplatePath: base + "/vscode-settings.json.tmpl", OutputPath: ".vscode/settings.json"},
		{TemplatePath: base + "/pre-commit-config.yaml.tmpl", OutputPath: ".pre-commit-config.yaml"},
	}
}

func (l *Linting) Generate(ctx piece.Context) error {
	return piece.RenderAndWrite(ctx, l.Files(ctx))
}

func linterConfig(lang string) string {
	switch lang {
	case "typescript":
		return ".eslintrc.json"
	case "python":
		return "ruff.toml"
	default:
		return ".golangci.yml"
	}
}
