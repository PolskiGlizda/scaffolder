package generator

import (
	"fmt"
	"io/fs"
	"path/filepath"

	"github.com/PolskiGlizda/scaffolder/internal/config"
	"github.com/PolskiGlizda/scaffolder/internal/piece"
	"github.com/PolskiGlizda/scaffolder/internal/tmpl"
	"github.com/PolskiGlizda/scaffolder/internal/ui"
)

// Generate runs all requested pieces and writes output files.
func Generate(cfg config.Config, templateFS fs.FS) error {
	outDir := cfg.OutDir
	if outDir == "" {
		outDir = cfg.ProjectName
	}
	outDir = filepath.Clean(outDir)

	pieces, err := piece.Ordered(cfg.Pieces)
	if err != nil {
		return err
	}

	var w piece.Writer
	if cfg.DryRun {
		w = &DryRunWriter{}
	} else {
		w = &RealWriter{Root: outDir}
	}

	pieceSet := make(map[string]bool, len(cfg.Pieces))
	for _, p := range cfg.Pieces {
		pieceSet[p] = true
	}
	pieceSet["foundation"] = true

	modulePath := cfg.ModulePath
	if modulePath == "" {
		modulePath = fmt.Sprintf("github.com/%s", cfg.ProjectName)
	}

	data := tmpl.TemplateData{
		ProjectName:  cfg.ProjectName,
		ModulePath:   modulePath,
		Language:     cfg.Language,
		DBDriver:     cfg.PieceOpts.PieceOpt("database", "driver"),
		AuthStrategy: cfg.PieceOpts.PieceOpt("auth", "strategy"),
		CIProvider:   cfg.PieceOpts.PieceOpt("cicd", "provider"),
		RouterLib:    cfg.PieceOpts.PieceOpt("routing", "lib"),
		HasPiece:     func(name string) bool { return pieceSet[name] },
		PieceOpt:     cfg.PieceOpts.PieceOpt,
	}

	ctx := piece.Context{
		Config:     cfg,
		OutDir:     outDir,
		TemplateFS: templateFS,
		Data:       data,
		Writer:     w,
	}

	for _, p := range pieces {
		before := len(w.Files())
		ui.StartPiece(p.Name())
		err := p.Generate(ctx)
		after := len(w.Files())
		ui.EndPiece(p.Name(), after-before, err)
		if err != nil {
			return fmt.Errorf("piece %s: %w", p.Name(), err)
		}
	}

	ui.PrintSummary(outDir, w.Files(), cfg.DryRun)
	return nil
}
