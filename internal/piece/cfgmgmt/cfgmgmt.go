package cfgmgmt

import (
	"fmt"

	"github.com/PolskiGlizda/scaffolder/internal/piece"
)

func init() { piece.Register(&CfgMgmt{}) }

type CfgMgmt struct{}

func (c *CfgMgmt) Name() string { return "cfgmgmt" }

func (c *CfgMgmt) Files(ctx piece.Context) []piece.FileSpec {
	base := fmt.Sprintf("templates/%s/cfgmgmt", ctx.Config.Language)
	return []piece.FileSpec{
		{TemplatePath: base + "/config.go.tmpl", OutputPath: "internal/config/config.go"},
		{TemplatePath: base + "/env.dev.example.tmpl", OutputPath: ".env.dev.example"},
	}
}

func (c *CfgMgmt) Generate(ctx piece.Context) error {
	return piece.RenderAndWrite(ctx, c.Files(ctx))
}
