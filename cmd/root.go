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
	configFile string
	dryRun     bool
	outDir     string
	template   string
)

var rootCmd = &cobra.Command{
	Use:   "scaffold",
	Short: "Generate production-ready web project boilerplate",
	Long: `scaffold generates a fully-wired web project from templates.

Run with no arguments for an interactive prompt, or provide a config file:

  scaffold --config myproject.yaml
  scaffold --config myproject.yaml --dry-run`,
	RunE: func(cmd *cobra.Command, args []string) error {
		flagSet := map[string]string{}
		if cmd.Flags().Changed("template") {
			flagSet["template"] = template
		}
		if cmd.Flags().Changed("out") {
			flagSet["out"] = outDir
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
	rootCmd.Flags().StringVar(&template, "template", "", "custom template source (URL or local path)")
}
