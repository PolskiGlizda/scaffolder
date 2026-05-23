package docker

import (
	"fmt"

	"github.com/PolskiGlizda/scaffolder/internal/piece"
)

func init() { piece.Register(&Docker{}) }

type Docker struct{}

func (d *Docker) Name() string { return "docker" }

func (d *Docker) Files(ctx piece.Context) []piece.FileSpec {
	base := fmt.Sprintf("templates/%s/docker", ctx.Config.Language)
	return []piece.FileSpec{
		{TemplatePath: base + "/Dockerfile.tmpl", OutputPath: "Dockerfile"},
		{TemplatePath: base + "/dockerignore.tmpl", OutputPath: ".dockerignore"},
		{TemplatePath: base + "/docker-compose.yml.tmpl", OutputPath: "docker-compose.yml"},
	}
}

func (d *Docker) Generate(ctx piece.Context) error {
	return piece.RenderAndWrite(ctx, d.Files(ctx))
}
