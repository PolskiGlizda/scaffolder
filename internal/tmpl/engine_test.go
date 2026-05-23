package tmpl_test

import (
	"testing"
	"testing/fstest"

	"github.com/PolskiGlizda/scaffolder/internal/tmpl"
)

func makeFS(files map[string]string) fstest.MapFS {
	fs := fstest.MapFS{}
	for path, content := range files {
		fs[path] = &fstest.MapFile{Data: []byte(content)}
	}
	return fs
}

func TestRender_SimpleSubstitution(t *testing.T) {
	fsys := makeFS(map[string]string{
		"templates/go/foundation/test.tmpl": "module {{.ModulePath}}\n",
	})
	data := tmpl.TemplateData{
		ModulePath: "github.com/acme/my-app",
		HasPiece:   func(string) bool { return false },
		PieceOpt:   func(_, _ string) string { return "" },
	}
	got, err := tmpl.Render("templates/go/foundation/test.tmpl", data, fsys)
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	want := "module github.com/acme/my-app\n"
	if string(got) != want {
		t.Errorf("got %q, want %q", string(got), want)
	}
}

func TestRender_HasPiece_True(t *testing.T) {
	fsys := makeFS(map[string]string{
		"t.tmpl": `{{if HasPiece "database"}}yes{{else}}no{{end}}`,
	})
	data := tmpl.TemplateData{
		HasPiece: func(name string) bool { return name == "database" },
		PieceOpt: func(_, _ string) string { return "" },
	}
	got, err := tmpl.Render("t.tmpl", data, fsys)
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if string(got) != "yes" {
		t.Errorf("got %q, want %q", string(got), "yes")
	}
}

func TestRender_HasPiece_False(t *testing.T) {
	fsys := makeFS(map[string]string{
		"t.tmpl": `{{if HasPiece "auth"}}yes{{else}}no{{end}}`,
	})
	data := tmpl.TemplateData{
		HasPiece: func(string) bool { return false },
		PieceOpt: func(_, _ string) string { return "" },
	}
	got, err := tmpl.Render("t.tmpl", data, fsys)
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if string(got) != "no" {
		t.Errorf("got %q, want %q", string(got), "no")
	}
}

func TestRender_PieceOpt(t *testing.T) {
	fsys := makeFS(map[string]string{
		"t.tmpl": `driver={{PieceOpt "database" "driver"}}`,
	})
	data := tmpl.TemplateData{
		HasPiece: func(string) bool { return true },
		PieceOpt: func(piece, key string) string {
			if piece == "database" && key == "driver" {
				return "postgres"
			}
			return ""
		},
	}
	got, err := tmpl.Render("t.tmpl", data, fsys)
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if string(got) != "driver=postgres" {
		t.Errorf("got %q, want %q", string(got), "driver=postgres")
	}
}

func TestRender_MissingTemplate(t *testing.T) {
	fsys := makeFS(map[string]string{})
	data := tmpl.TemplateData{
		HasPiece: func(string) bool { return false },
		PieceOpt: func(_, _ string) string { return "" },
	}
	_, err := tmpl.Render("nonexistent.tmpl", data, fsys)
	if err == nil {
		t.Error("expected error for missing template")
	}
}

func TestRender_InvalidTemplate(t *testing.T) {
	fsys := makeFS(map[string]string{
		"bad.tmpl": `{{.Unclosed`,
	})
	data := tmpl.TemplateData{
		HasPiece: func(string) bool { return false },
		PieceOpt: func(_, _ string) string { return "" },
	}
	_, err := tmpl.Render("bad.tmpl", data, fsys)
	if err == nil {
		t.Error("expected error for invalid template syntax")
	}
}
