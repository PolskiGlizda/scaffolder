package routing

import (
	"fmt"

	"github.com/PolskiGlizda/scaffolder/internal/piece"
)

func init() { piece.Register(&Routing{}) }

type Routing struct{}

func (r *Routing) Name() string { return "routing" }

func (r *Routing) Files(ctx piece.Context) []piece.FileSpec {
	lang := ctx.Config.Language
	base := fmt.Sprintf("templates/%s/routing", lang)
	switch lang {
	case "typescript":
		return []piece.FileSpec{
			{TemplatePath: base + "/main.ts.tmpl", OutputPath: "src/index.ts"},
			{TemplatePath: base + "/router.ts.tmpl", OutputPath: "src/router.ts"},
			{TemplatePath: base + "/health.ts.tmpl", OutputPath: "src/health.ts"},
			{TemplatePath: base + "/validate.ts.tmpl", OutputPath: "src/validate.ts"},
		}
	case "python":
		return []piece.FileSpec{
			{TemplatePath: base + "/main.py.tmpl", OutputPath: "app/main.py"},
			{TemplatePath: base + "/router.py.tmpl", OutputPath: "app/api/router.py"},
			{TemplatePath: base + "/health.py.tmpl", OutputPath: "app/api/health.py"},
			{TemplatePath: base + "/schemas.py.tmpl", OutputPath: "app/schemas.py"},
		}
	default:
		return []piece.FileSpec{
			{TemplatePath: base + "/main.go.tmpl", OutputPath: "cmd/server/main.go"},
			{TemplatePath: base + "/router.go.tmpl", OutputPath: "internal/router/router.go"},
			{TemplatePath: base + "/health.go.tmpl", OutputPath: "internal/router/health.go"},
			{TemplatePath: base + "/validate.go.tmpl", OutputPath: "internal/router/validate.go"},
		}
	}
}

func (r *Routing) Generate(ctx piece.Context) error {
	return piece.RenderAndWrite(ctx, r.Files(ctx))
}
