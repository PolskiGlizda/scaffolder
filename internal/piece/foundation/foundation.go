package foundation

import (
	"fmt"

	"github.com/PolskiGlizda/scaffolder/internal/piece"
)

func init() { piece.Register(&Foundation{}) }

type Foundation struct{}

func (f *Foundation) Name() string { return "foundation" }

func (f *Foundation) Files(ctx piece.Context) []piece.FileSpec {
	lang := ctx.Config.Language
	base := fmt.Sprintf("templates/%s/foundation", lang)
	specs := []piece.FileSpec{
		{TemplatePath: base + "/gitignore.tmpl", OutputPath: ".gitignore"},
		{TemplatePath: base + "/README.md.tmpl", OutputPath: "README.md"},
		{TemplatePath: base + "/editorconfig.tmpl", OutputPath: ".editorconfig"},
		{TemplatePath: base + "/env.example.tmpl", OutputPath: ".env.example"},
		{TemplatePath: base + "/manifest.tmpl", OutputPath: manifestName(lang)},
	}
	switch lang {
	case "go":
		specs = append(specs, piece.FileSpec{
			TemplatePath: base + "/air.toml.tmpl",
			OutputPath:   ".air.toml",
		})
	case "typescript":
		specs = append(specs, piece.FileSpec{
			TemplatePath: base + "/tsconfig.json.tmpl",
			OutputPath:   "tsconfig.json",
		})
	}
	return specs
}

func (f *Foundation) Generate(ctx piece.Context) error {
	return piece.RenderAndWrite(ctx, f.Files(ctx))
}

func manifestName(lang string) string {
	switch lang {
	case "typescript":
		return "package.json"
	case "python":
		return "requirements.txt"
	default:
		return "go.mod"
	}
}
