package auth

import (
	"fmt"

	"github.com/PolskiGlizda/scaffolder/internal/piece"
)

func init() { piece.Register(&Auth{}) }

type Auth struct{}

func (a *Auth) Name() string { return "auth" }

func (a *Auth) Files(ctx piece.Context) []piece.FileSpec {
	lang := ctx.Config.Language
	strategy := ctx.Config.PieceOpts.PieceOpt("auth", "strategy")
	if strategy == "" {
		strategy = "jwt"
	}
	base := fmt.Sprintf("templates/%s/auth/%s", lang, strategy)
	switch lang {
	case "typescript":
		specs := []piece.FileSpec{
			{TemplatePath: base + "/middleware.ts.tmpl", OutputPath: "src/auth/middleware.ts"},
			{TemplatePath: base + "/handler.ts.tmpl", OutputPath: "src/auth/handler.ts"},
			{TemplatePath: base + "/token.ts.tmpl", OutputPath: "src/auth/token.ts"},
		}
		if strategy == "session" {
			specs = append(specs, piece.FileSpec{
				TemplatePath: base + "/store.ts.tmpl",
				OutputPath:   "src/auth/store.ts",
			})
		}
		return specs
	case "python":
		specs := []piece.FileSpec{
			{TemplatePath: base + "/middleware.py.tmpl", OutputPath: "app/auth/middleware.py"},
			{TemplatePath: base + "/handler.py.tmpl", OutputPath: "app/auth/handler.py"},
			{TemplatePath: base + "/token.py.tmpl", OutputPath: "app/auth/token.py"},
		}
		if strategy == "session" {
			specs = append(specs, piece.FileSpec{
				TemplatePath: base + "/store.py.tmpl",
				OutputPath:   "app/auth/store.py",
			})
		}
		return specs
	default:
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
}

func (a *Auth) Generate(ctx piece.Context) error {
	return piece.RenderAndWrite(ctx, a.Files(ctx))
}
