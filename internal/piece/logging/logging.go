package logging

import (
	"fmt"

	"github.com/PolskiGlizda/scaffolder/internal/piece"
)

func init() { piece.Register(&Logging{}) }

type Logging struct{}

func (l *Logging) Name() string { return "logging" }

func (l *Logging) Files(ctx piece.Context) []piece.FileSpec {
	lang := ctx.Config.Language
	base := fmt.Sprintf("templates/%s/logging", lang)
	switch lang {
	case "typescript":
		return []piece.FileSpec{
			{TemplatePath: base + "/logger.ts.tmpl", OutputPath: "src/logger/logger.ts"},
			{TemplatePath: base + "/middleware.ts.tmpl", OutputPath: "src/logger/middleware.ts"},
		}
	case "python":
		return []piece.FileSpec{
			{TemplatePath: base + "/logger.py.tmpl", OutputPath: "app/logger/logger.py"},
			{TemplatePath: base + "/middleware.py.tmpl", OutputPath: "app/logger/middleware.py"},
		}
	default:
		return []piece.FileSpec{
			{TemplatePath: base + "/logger.go.tmpl", OutputPath: "internal/logger/logger.go"},
			{TemplatePath: base + "/middleware.go.tmpl", OutputPath: "internal/logger/middleware.go"},
		}
	}
}

func (l *Logging) Generate(ctx piece.Context) error {
	return piece.RenderAndWrite(ctx, l.Files(ctx))
}
