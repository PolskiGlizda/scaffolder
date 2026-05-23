package security

import (
	"fmt"

	"github.com/PolskiGlizda/scaffolder/internal/piece"
)

func init() { piece.Register(&Security{}) }

type Security struct{}

func (s *Security) Name() string { return "security" }

func (s *Security) Files(ctx piece.Context) []piece.FileSpec {
	base := fmt.Sprintf("templates/%s/security", ctx.Config.Language)
	return []piece.FileSpec{
		{TemplatePath: base + "/cors.go.tmpl", OutputPath: "internal/middleware/cors.go"},
		{TemplatePath: base + "/ratelimit.go.tmpl", OutputPath: "internal/middleware/ratelimit.go"},
		{TemplatePath: base + "/headers.go.tmpl", OutputPath: "internal/middleware/headers.go"},
	}
}

func (s *Security) Generate(ctx piece.Context) error {
	return piece.RenderAndWrite(ctx, s.Files(ctx))
}
