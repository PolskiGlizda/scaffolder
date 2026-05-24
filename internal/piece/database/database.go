package database

import (
	"fmt"

	"github.com/PolskiGlizda/scaffolder/internal/piece"
)

func init() { piece.Register(&Database{}) }

type Database struct{}

func (d *Database) Name() string { return "database" }

func (d *Database) Files(ctx piece.Context) []piece.FileSpec {
	lang := ctx.Config.Language
	driver := ctx.Config.PieceOpts.PieceOpt("database", "driver")
	if driver == "" {
		driver = "postgres"
	}
	base := fmt.Sprintf("templates/%s/database/%s", lang, driver)
	switch lang {
	case "typescript":
		return []piece.FileSpec{
			{TemplatePath: base + "/db.ts.tmpl", OutputPath: "src/db/db.ts"},
			{TemplatePath: base + "/seed.ts.tmpl", OutputPath: "src/db/seed.ts"},
			{TemplatePath: base + "/migrations/0001_init.up.sql.tmpl", OutputPath: "drizzle/migrations/0001_init.up.sql"},
			{TemplatePath: base + "/migrations/0001_init.down.sql.tmpl", OutputPath: "drizzle/migrations/0001_init.down.sql"},
		}
	case "python":
		return []piece.FileSpec{
			{TemplatePath: base + "/db.py.tmpl", OutputPath: "app/db/db.py"},
			{TemplatePath: base + "/seed.py.tmpl", OutputPath: "app/db/seed.py"},
			{TemplatePath: base + "/migrations/0001_init.up.sql.tmpl", OutputPath: "migrations/0001_init.up.sql"},
			{TemplatePath: base + "/migrations/0001_init.down.sql.tmpl", OutputPath: "migrations/0001_init.down.sql"},
		}
	default:
		return []piece.FileSpec{
			{TemplatePath: base + "/db.go.tmpl", OutputPath: "internal/db/db.go"},
			{TemplatePath: base + "/seed.go.tmpl", OutputPath: "internal/db/seed.go"},
			{TemplatePath: base + "/migrations/000001_init.up.sql.tmpl", OutputPath: "migrations/000001_init.up.sql"},
			{TemplatePath: base + "/migrations/000001_init.down.sql.tmpl", OutputPath: "migrations/000001_init.down.sql"},
		}
	}
}

func (d *Database) Generate(ctx piece.Context) error {
	return piece.RenderAndWrite(ctx, d.Files(ctx))
}
