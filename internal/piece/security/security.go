package security

import (
	"fmt"

	"github.com/PolskiGlizda/scaffolder/internal/piece"
)

func init() { piece.Register(&Security{}) }

type Security struct{}

func (s *Security) Name() string { return "security" }

func (s *Security) Files(ctx piece.Context) []piece.FileSpec {
	lang := ctx.Config.Language
	base := fmt.Sprintf("templates/%s/security", lang)
	switch lang {
	case "typescript":
		return []piece.FileSpec{
			{TemplatePath: base + "/cors.ts.tmpl", OutputPath: "src/middleware/cors.ts"},
			{TemplatePath: base + "/ratelimit.ts.tmpl", OutputPath: "src/middleware/ratelimit.ts"},
			{TemplatePath: base + "/headers.ts.tmpl", OutputPath: "src/middleware/headers.ts"},
		}
	case "python":
		return []piece.FileSpec{
			{TemplatePath: base + "/cors.py.tmpl", OutputPath: "app/middleware/cors.py"},
			{TemplatePath: base + "/ratelimit.py.tmpl", OutputPath: "app/middleware/ratelimit.py"},
			{TemplatePath: base + "/headers.py.tmpl", OutputPath: "app/middleware/headers.py"},
		}
	default:
		return []piece.FileSpec{
			{TemplatePath: base + "/cors.go.tmpl", OutputPath: "internal/middleware/cors.go"},
			{TemplatePath: base + "/ratelimit.go.tmpl", OutputPath: "internal/middleware/ratelimit.go"},
			{TemplatePath: base + "/headers.go.tmpl", OutputPath: "internal/middleware/headers.go"},
		}
	}
}

func (s *Security) Generate(ctx piece.Context) error {
	return piece.RenderAndWrite(ctx, s.Files(ctx))
}
