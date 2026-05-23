package cmd

import (
	"fmt"
	"os"

	embedfs "github.com/PolskiGlizda/scaffolder/embed"
	"github.com/PolskiGlizda/scaffolder/internal/config"
	"github.com/PolskiGlizda/scaffolder/internal/runner"

	// register all pieces via init()
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/auth"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/cfgmgmt"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/cicd"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/database"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/docker"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/errorhandling"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/foundation"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/linting"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/logging"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/makefile"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/routing"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/security"
	_ "github.com/PolskiGlizda/scaffolder/internal/piece/testing"

	"github.com/spf13/cobra"
)

var (
	configFile  string
	dryRun      bool
	outDir      string
	tmplSource  string
	projectName string
	language    string
	modulePath  string
)

var rootCmd = &cobra.Command{
	SilenceUsage: true,
	Use:          "scaffold",
	Short: "Generate production-ready web project boilerplate",
	Long: `scaffold generates a fully-wired web project from templates.

Run with no arguments for an interactive guided prompt, point at a config
file, or pass flags directly:

  scaffold --name my-api --language go --module github.com/acme/my-api
  scaffold --config myproject.yaml
  scaffold --config myproject.yaml --dry-run`,
	RunE: func(cmd *cobra.Command, args []string) error {
		flagSet := map[string]string{}
		for _, f := range []string{"name", "language", "module", "out", "template"} {
			if cmd.Flags().Changed(f) {
				switch f {
				case "name":
					flagSet["name"] = projectName
				case "language":
					flagSet["language"] = language
				case "module":
					flagSet["module"] = modulePath
				case "out":
					flagSet["out"] = outDir
				case "template":
					flagSet["template"] = tmplSource
				}
			}
		}
		flagCfg := config.FlagsToConfig(flagSet, dryRun)
		return runner.Run(flagCfg, configFile, embedfs.FS)
	},
}

// Execute is the entry point called from main.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringVarP(&configFile, "config", "c", "", "path to config file (JSON, YAML, or XML)")
	rootCmd.Flags().BoolVar(&dryRun, "dry-run", false, "preview generated files without writing them")
	rootCmd.Flags().StringVarP(&outDir, "out", "o", "", "output directory (default: project name)")
	rootCmd.Flags().StringVar(&tmplSource, "template", "", "custom template source (URL or local path)")
	rootCmd.Flags().StringVarP(&projectName, "name", "n", "", "project name")
	rootCmd.Flags().StringVarP(&language, "language", "l", "", "target language: go, typescript, python")
	rootCmd.Flags().StringVarP(&modulePath, "module", "m", "", "Go module path (e.g. github.com/acme/my-api)")
}
