package logging

import (
	"fmt"

	"github.com/PolskiGlizda/scaffolder/internal/piece"
)

func init() { piece.Register(&Logging{}) }

type Logging struct{}

func (l *Logging) Name() string { return "logging" }

func (l *Logging) Files(ctx piece.Context) []piece.FileSpec {
	base := fmt.Sprintf("templates/%s/logging", ctx.Config.Language)
	return []piece.FileSpec{
		{TemplatePath: base + "/logger.go.tmpl", OutputPath: "internal/logger/logger.go"},
		{TemplatePath: base + "/middleware.go.tmpl", OutputPath: "internal/logger/middleware.go"},
	}
}

func (l *Logging) Generate(ctx piece.Context) error {
	return piece.RenderAndWrite(ctx, l.Files(ctx))
}
