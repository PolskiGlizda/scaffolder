package testing

import (
	"fmt"

	"github.com/PolskiGlizda/scaffolder/internal/piece"
)

func init() { piece.Register(&Testing{}) }

type Testing struct{}

func (t *Testing) Name() string { return "testing" }

func (t *Testing) Files(ctx piece.Context) []piece.FileSpec {
	base := fmt.Sprintf("templates/%s/testing", ctx.Config.Language)
	return []piece.FileSpec{
		{TemplatePath: base + "/unit_test.go.tmpl", OutputPath: "internal/router/health_test.go"},
		{TemplatePath: base + "/integration_test.go.tmpl", OutputPath: "tests/integration/health_test.go"},
		{TemplatePath: base + "/testdb.go.tmpl", OutputPath: "tests/testdb/testdb.go"},
	}
}

func (t *Testing) Generate(ctx piece.Context) error {
	return piece.RenderAndWrite(ctx, t.Files(ctx))
}
