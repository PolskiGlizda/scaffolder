package routing

import (
	"fmt"

	"github.com/PolskiGlizda/scaffolder/internal/piece"
)

func init() { piece.Register(&Routing{}) }

type Routing struct{}

func (r *Routing) Name() string { return "routing" }

func (r *Routing) Files(ctx piece.Context) []piece.FileSpec {
	base := fmt.Sprintf("templates/%s/routing", ctx.Config.Language)
	return []piece.FileSpec{
		{TemplatePath: base + "/main.go.tmpl", OutputPath: "cmd/server/main.go"},
		{TemplatePath: base + "/router.go.tmpl", OutputPath: "internal/router/router.go"},
		{TemplatePath: base + "/health.go.tmpl", OutputPath: "internal/router/health.go"},
		{TemplatePath: base + "/validate.go.tmpl", OutputPath: "internal/router/validate.go"},
	}
}

func (r *Routing) Generate(ctx piece.Context) error {
	return piece.RenderAndWrite(ctx, r.Files(ctx))
}
