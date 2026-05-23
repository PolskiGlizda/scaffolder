package cicd

import (
	"fmt"

	"github.com/PolskiGlizda/scaffolder/internal/piece"
)

func init() { piece.Register(&CICD{}) }

type CICD struct{}

func (c *CICD) Name() string { return "cicd" }

func (c *CICD) Files(ctx piece.Context) []piece.FileSpec {
	provider := ctx.Config.PieceOpts.PieceOpt("cicd", "provider")
	if provider == "" {
		provider = "github"
	}
	base := fmt.Sprintf("templates/%s/cicd/%s", ctx.Config.Language, provider)

	var outPath string
	switch provider {
	case "gitlab":
		outPath = ".gitlab-ci.yml"
	default:
		outPath = ".github/workflows/ci.yml"
	}

	return []piece.FileSpec{
		{TemplatePath: base + "/ci.yml.tmpl", OutputPath: outPath},
	}
}

func (c *CICD) Generate(ctx piece.Context) error {
	return piece.RenderAndWrite(ctx, c.Files(ctx))
}
