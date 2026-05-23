package piece

import (
	"io/fs"

	"github.com/PolskiGlizda/scaffolder/internal/config"
	"github.com/PolskiGlizda/scaffolder/internal/tmpl"
)

// Writer abstracts filesystem writes so dry-run can swap in a no-op implementation.
type Writer interface {
	Write(path string, content []byte) error
	MkdirAll(path string) error
	Files() []string
}

// FileSpec pairs a template path (inside TemplateFS) with the output path (relative to OutDir).
type FileSpec struct {
	TemplatePath string
	OutputPath   string
}

// Context carries everything a piece needs to generate its files.
type Context struct {
	Config     config.Config
	OutDir     string
	TemplateFS fs.FS
	Data       tmpl.TemplateData
	Writer     Writer
}

// Piece is implemented by every generatable module.
type Piece interface {
	Name() string
	Files(ctx Context) []FileSpec
	Generate(ctx Context) error
}

// RenderAndWrite is a helper used by most pieces: render each FileSpec and write it.
func RenderAndWrite(ctx Context, specs []FileSpec) error {
	for _, spec := range specs {
		content, err := tmpl.Render(spec.TemplatePath, ctx.Data, ctx.TemplateFS)
		if err != nil {
			return err
		}
		if err := ctx.Writer.Write(spec.OutputPath, content); err != nil {
			return err
		}
	}
	return nil
}
