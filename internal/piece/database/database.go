package database

import (
	"fmt"

	"github.com/PolskiGlizda/scaffolder/internal/piece"
)

func init() { piece.Register(&Database{}) }

type Database struct{}

func (d *Database) Name() string { return "database" }

func (d *Database) Files(ctx piece.Context) []piece.FileSpec {
	driver := ctx.Config.PieceOpts.PieceOpt("database", "driver")
	if driver == "" {
		driver = "postgres"
	}
	base := fmt.Sprintf("templates/%s/database/%s", ctx.Config.Language, driver)
	return []piece.FileSpec{
		{TemplatePath: base + "/db.go.tmpl", OutputPath: "internal/db/db.go"},
		{TemplatePath: base + "/seed.go.tmpl", OutputPath: "internal/db/seed.go"},
		{TemplatePath: base + "/migrations/000001_init.up.sql.tmpl", OutputPath: "migrations/000001_init.up.sql"},
		{TemplatePath: base + "/migrations/000001_init.down.sql.tmpl", OutputPath: "migrations/000001_init.down.sql"},
	}
}

func (d *Database) Generate(ctx piece.Context) error {
	return piece.RenderAndWrite(ctx, d.Files(ctx))
}
