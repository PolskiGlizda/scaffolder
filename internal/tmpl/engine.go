package tmpl

import (
	"bytes"
	"fmt"
	"io/fs"
	"text/template"
)

// TemplateData is passed to every template during rendering.
type TemplateData struct {
	ProjectName  string
	ModulePath   string
	Language     string
	DBDriver     string   // "postgres" | "mariadb" | "sqlite"
	AuthStrategy string   // "jwt" | "session"
	CIProvider   string   // "github" | "gitlab"
	RouterLib    string   // "nethttp" | "chi"
	HasPiece     func(string) bool
	PieceOpt     func(piece, key string) string
}

// Render reads tplPath from fsys, executes it with data, and returns the result.
func Render(tplPath string, data TemplateData, fsys fs.FS) ([]byte, error) {
	raw, err := fs.ReadFile(fsys, tplPath)
	if err != nil {
		return nil, fmt.Errorf("reading template %s: %w", tplPath, err)
	}

	funcMap := template.FuncMap{
		"HasPiece": data.HasPiece,
		"PieceOpt": data.PieceOpt,
	}

	t, err := template.New(tplPath).Funcs(funcMap).Parse(string(raw))
	if err != nil {
		return nil, fmt.Errorf("parsing template %s: %w", tplPath, err)
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("executing template %s: %w", tplPath, err)
	}
	return buf.Bytes(), nil
}
