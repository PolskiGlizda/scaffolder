package errorhandling

import (
	"fmt"

	"github.com/PolskiGlizda/scaffolder/internal/piece"
)

func init() { piece.Register(&ErrorHandling{}) }

type ErrorHandling struct{}

func (e *ErrorHandling) Name() string { return "errorhandling" }

func (e *ErrorHandling) Files(ctx piece.Context) []piece.FileSpec {
	base := fmt.Sprintf("templates/%s/errorhandling", ctx.Config.Language)
	return []piece.FileSpec{
		{TemplatePath: base + "/errors.go.tmpl", OutputPath: "internal/errors/errors.go"},
		{TemplatePath: base + "/middleware.go.tmpl", OutputPath: "internal/errors/middleware.go"},
	}
}

func (e *ErrorHandling) Generate(ctx piece.Context) error {
	return piece.RenderAndWrite(ctx, e.Files(ctx))
}
