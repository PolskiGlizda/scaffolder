package testing

import (
	"fmt"

	"github.com/PolskiGlizda/scaffolder/internal/piece"
)

func init() { piece.Register(&Testing{}) }

type Testing struct{}

func (t *Testing) Name() string { return "testing" }

func (t *Testing) Files(ctx piece.Context) []piece.FileSpec {
	lang := ctx.Config.Language
	base := fmt.Sprintf("templates/%s/testing", lang)
	switch lang {
	case "typescript":
		return []piece.FileSpec{
			{TemplatePath: base + "/unit_test.ts.tmpl", OutputPath: "src/__tests__/health.test.ts"},
			{TemplatePath: base + "/integration_test.ts.tmpl", OutputPath: "src/__tests__/integration.test.ts"},
			{TemplatePath: base + "/testdb.ts.tmpl", OutputPath: "src/__tests__/testdb.ts"},
		}
	case "python":
		return []piece.FileSpec{
			{TemplatePath: base + "/test_health.py.tmpl", OutputPath: "tests/test_health.py"},
			{TemplatePath: base + "/test_integration.py.tmpl", OutputPath: "tests/test_integration.py"},
			{TemplatePath: base + "/conftest.py.tmpl", OutputPath: "tests/conftest.py"},
		}
	default:
		return []piece.FileSpec{
			{TemplatePath: base + "/unit_test.go.tmpl", OutputPath: "internal/router/health_test.go"},
			{TemplatePath: base + "/integration_test.go.tmpl", OutputPath: "tests/integration/health_test.go"},
			{TemplatePath: base + "/testdb.go.tmpl", OutputPath: "tests/testdb/testdb.go"},
		}
	}
}

func (t *Testing) Generate(ctx piece.Context) error {
	return piece.RenderAndWrite(ctx, t.Files(ctx))
}
