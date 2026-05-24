package errorhandling

import (
	"fmt"

	"github.com/PolskiGlizda/scaffolder/internal/piece"
)

func init() { piece.Register(&ErrorHandling{}) }

type ErrorHandling struct{}

func (e *ErrorHandling) Name() string { return "errorhandling" }

func (e *ErrorHandling) Files(ctx piece.Context) []piece.FileSpec {
	lang := ctx.Config.Language
	base := fmt.Sprintf("templates/%s/errorhandling", lang)
	switch lang {
	case "typescript":
		return []piece.FileSpec{
			{TemplatePath: base + "/errors.ts.tmpl", OutputPath: "src/errors/errors.ts"},
			{TemplatePath: base + "/middleware.ts.tmpl", OutputPath: "src/errors/middleware.ts"},
		}
	case "python":
		return []piece.FileSpec{
			{TemplatePath: base + "/errors.py.tmpl", OutputPath: "app/errors/errors.py"},
			{TemplatePath: base + "/middleware.py.tmpl", OutputPath: "app/errors/middleware.py"},
		}
	default:
		return []piece.FileSpec{
			{TemplatePath: base + "/errors.go.tmpl", OutputPath: "internal/errors/errors.go"},
			{TemplatePath: base + "/middleware.go.tmpl", OutputPath: "internal/errors/middleware.go"},
		}
	}
}

func (e *ErrorHandling) Generate(ctx piece.Context) error {
	return piece.RenderAndWrite(ctx, e.Files(ctx))
}
