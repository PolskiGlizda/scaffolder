package makefile

import (
	"fmt"

	"github.com/PolskiGlizda/scaffolder/internal/piece"
)

func init() { piece.Register(&Makefile{}) }

type Makefile struct{}

func (m *Makefile) Name() string { return "makefile" }

func (m *Makefile) Files(ctx piece.Context) []piece.FileSpec {
	base := fmt.Sprintf("templates/%s/makefile", ctx.Config.Language)
	return []piece.FileSpec{
		{TemplatePath: base + "/Makefile.tmpl", OutputPath: "Makefile"},
	}
}

func (m *Makefile) Generate(ctx piece.Context) error {
	return piece.RenderAndWrite(ctx, m.Files(ctx))
}
