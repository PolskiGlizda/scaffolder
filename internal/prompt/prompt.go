package prompt

import (
	"fmt"
	"regexp"

	"github.com/PolskiGlizda/scaffolder/internal/config"
	"github.com/PolskiGlizda/scaffolder/internal/piece"
	"github.com/charmbracelet/huh"
)

var nameRe = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

// Run fills in any missing required fields in cfg via an interactive huh form.
func Run(cfg *config.Config) error {
	var fields []huh.Field

	if cfg.ProjectName == "" {
		fields = append(fields, huh.NewInput().
			Title("Project name").
			Description("Filesystem-safe identifier (letters, digits, - _)").
			Value(&cfg.ProjectName).
			Validate(func(s string) error {
				if s == "" {
					return fmt.Errorf("project name cannot be empty")
				}
				if !nameRe.MatchString(s) {
					return fmt.Errorf("only letters, digits, hyphens, and underscores allowed")
				}
				return nil
			}),
		)
	}

	if cfg.Language == "" {
		fields = append(fields, huh.NewSelect[string]().
			Title("Language").
			Options(
				huh.NewOption("Go", "go"),
				huh.NewOption("TypeScript / Bun", "typescript"),
				huh.NewOption("Python / FastAPI", "python"),
			).
			Value(&cfg.Language),
		)
	}

	allPieces := piece.All()
	if len(cfg.Pieces) == 0 {
		opts := make([]huh.Option[string], len(allPieces))
		for i, p := range allPieces {
			opts[i] = huh.NewOption(p, p).Selected(true)
		}
		fields = append(fields, huh.NewMultiSelect[string]().
			Title("Pieces to generate").
			Description("All pre-selected. Space to toggle, Enter to confirm.").
			Options(opts...).
			Value(&cfg.Pieces),
		)
	}

	if cfg.OutDir == "" {
		fields = append(fields, huh.NewInput().
			Title("Output directory").
			Description("Leave blank to use the project name").
			Value(&cfg.OutDir),
		)
	}

	if len(fields) == 0 {
		return nil
	}

	form := huh.NewForm(huh.NewGroup(fields...))
	if err := form.Run(); err != nil {
		return fmt.Errorf("interactive prompt: %w", err)
	}

	// piece-specific option prompts — run after main form so we know which pieces are selected
	if err := runPieceOptions(cfg); err != nil {
		return err
	}

	// final confirmation
	return runConfirmation(cfg)
}

func runPieceOptions(cfg *config.Config) error {
	pieceSet := make(map[string]bool, len(cfg.Pieces))
	for _, p := range cfg.Pieces {
		pieceSet[p] = true
	}

	if cfg.PieceOpts == nil {
		cfg.PieceOpts = config.PieceOptions{}
	}

	var fields []huh.Field

	var (
		dbDriver  string
		authStrat string
		ciProv    string
		routerLib string
	)

	if cfg.Language == "go" && cfg.ModulePath == "" {
		cfg.ModulePath = fmt.Sprintf("github.com/%s", cfg.ProjectName)
		fields = append(fields, huh.NewInput().
			Title("Go module path").
			Description("Used in go.mod and import paths").
			Value(&cfg.ModulePath),
		)
	}

	if pieceSet["database"] && cfg.PieceOpts.PieceOpt("database", "driver") == "" {
		dbDriver = "postgres"
		fields = append(fields, huh.NewSelect[string]().
			Title("Database driver").
			Options(
				huh.NewOption("PostgreSQL", "postgres"),
				huh.NewOption("MariaDB", "mariadb"),
				huh.NewOption("SQLite", "sqlite"),
			).
			Value(&dbDriver),
		)
	}

	if pieceSet["auth"] && cfg.PieceOpts.PieceOpt("auth", "strategy") == "" {
		authStrat = "jwt"
		fields = append(fields, huh.NewSelect[string]().
			Title("Auth strategy").
			Options(
				huh.NewOption("JWT", "jwt"),
				huh.NewOption("Session-based", "session"),
			).
			Value(&authStrat),
		)
	}

	if pieceSet["cicd"] && cfg.PieceOpts.PieceOpt("cicd", "provider") == "" {
		ciProv = "github"
		fields = append(fields, huh.NewSelect[string]().
			Title("CI/CD provider").
			Options(
				huh.NewOption("GitHub Actions", "github"),
				huh.NewOption("GitLab CI", "gitlab"),
			).
			Value(&ciProv),
		)
	}

	if pieceSet["routing"] && cfg.Language == "go" && cfg.PieceOpts.PieceOpt("routing", "lib") == "" {
		routerLib = "nethttp"
		fields = append(fields, huh.NewSelect[string]().
			Title("Router library (Go)").
			Options(
				huh.NewOption("net/http (stdlib)", "nethttp"),
				huh.NewOption("chi", "chi"),
			).
			Value(&routerLib),
		)
	}

	if len(fields) == 0 {
		return nil
	}

	form := huh.NewForm(huh.NewGroup(fields...))
	if err := form.Run(); err != nil {
		return fmt.Errorf("piece options prompt: %w", err)
	}

	// write collected values back into PieceOpts
	if dbDriver != "" {
		cfg.PieceOpts["database"] = map[string]string{"driver": dbDriver}
	}
	if authStrat != "" {
		cfg.PieceOpts["auth"] = map[string]string{"strategy": authStrat}
	}
	if ciProv != "" {
		cfg.PieceOpts["cicd"] = map[string]string{"provider": ciProv}
	}
	if routerLib != "" {
		cfg.PieceOpts["routing"] = map[string]string{"lib": routerLib}
	}
	return nil
}

func runConfirmation(cfg *config.Config) error {
	confirmed := true
	form := huh.NewForm(huh.NewGroup(
		huh.NewConfirm().
			Title(fmt.Sprintf("Generate %q (%s) with %d pieces?", cfg.ProjectName, cfg.Language, len(cfg.Pieces))).
			Value(&confirmed),
	))
	if err := form.Run(); err != nil {
		return fmt.Errorf("confirmation: %w", err)
	}
	if !confirmed {
		return fmt.Errorf("aborted by user")
	}
	return nil
}
