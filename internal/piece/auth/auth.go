package auth

import (
	"fmt"

	"github.com/PolskiGlizda/scaffolder/internal/piece"
)

func init() { piece.Register(&Auth{}) }

type Auth struct{}

func (a *Auth) Name() string { return "auth" }

func (a *Auth) Files(ctx piece.Context) []piece.FileSpec {
	strategy := ctx.Config.PieceOpts.PieceOpt("auth", "strategy")
	if strategy == "" {
		strategy = "jwt"
	}
	base := fmt.Sprintf("templates/%s/auth/%s", ctx.Config.Language, strategy)
	specs := []piece.FileSpec{
		{TemplatePath: base + "/middleware.go.tmpl", OutputPath: "internal/auth/middleware.go"},
		{TemplatePath: base + "/handler.go.tmpl", OutputPath: "internal/auth/handler.go"},
		{TemplatePath: base + "/token.go.tmpl", OutputPath: "internal/auth/token.go"},
		{TemplatePath: base + "/password.go.tmpl", OutputPath: "internal/auth/password.go"},
	}
	if strategy == "session" {
		specs = append(specs, piece.FileSpec{
			TemplatePath: base + "/store.go.tmpl",
			OutputPath:   "internal/auth/store.go",
		})
	}
	return specs
}

func (a *Auth) Generate(ctx piece.Context) error {
	return piece.RenderAndWrite(ctx, a.Files(ctx))
}
