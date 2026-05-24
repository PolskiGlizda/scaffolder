package cfgmgmt

import (
	"fmt"

	"github.com/PolskiGlizda/scaffolder/internal/piece"
)

func init() { piece.Register(&CfgMgmt{}) }

type CfgMgmt struct{}

func (c *CfgMgmt) Name() string { return "cfgmgmt" }

func (c *CfgMgmt) Files(ctx piece.Context) []piece.FileSpec {
	lang := ctx.Config.Language
	base := fmt.Sprintf("templates/%s/cfgmgmt", lang)
	switch lang {
	case "typescript":
		return []piece.FileSpec{
			{TemplatePath: base + "/config.ts.tmpl", OutputPath: "src/config/config.ts"},
			{TemplatePath: base + "/env.dev.example.tmpl", OutputPath: ".env.dev.example"},
		}
	case "python":
		return []piece.FileSpec{
			{TemplatePath: base + "/config.py.tmpl", OutputPath: "app/config/config.py"},
			{TemplatePath: base + "/env.dev.example.tmpl", OutputPath: ".env.dev.example"},
		}
	default:
		return []piece.FileSpec{
			{TemplatePath: base + "/config.go.tmpl", OutputPath: "internal/config/config.go"},
			{TemplatePath: base + "/env.dev.example.tmpl", OutputPath: ".env.dev.example"},
		}
	}
}

func (c *CfgMgmt) Generate(ctx piece.Context) error {
	return piece.RenderAndWrite(ctx, c.Files(ctx))
}
