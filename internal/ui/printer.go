package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/PolskiGlizda/scaffolder/internal/config"
	"github.com/charmbracelet/lipgloss"
)

var (
	stylePieceName = lipgloss.NewStyle().Foreground(lipgloss.Color("6")).Bold(true)  // cyan
	styleDone      = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))             // green
	styleFail      = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))             // red
	styleDim       = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))             // dim
	styleBox       = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("4")).
			Padding(0, 1)
	styleDryRun = lipgloss.NewStyle().Foreground(lipgloss.Color("3")).Bold(true) // yellow
)

// StartPiece prints the "generating..." line for a piece.
func StartPiece(name string) {
	fmt.Fprintf(os.Stderr, "  %s  %s\n",
		stylePieceName.Render(fmt.Sprintf("[%-14s]", name)),
		styleDim.Render("generating..."),
	)
}

// EndPiece overwrites the last line with the result.
func EndPiece(name string, fileCount int, err error) {
	// move cursor up one line and clear it
	fmt.Fprint(os.Stderr, "\033[1A\033[2K")
	if err != nil {
		fmt.Fprintf(os.Stderr, "  %s  %s\n",
			stylePieceName.Render(fmt.Sprintf("[%-14s]", name)),
			styleFail.Render(fmt.Sprintf("failed: %v", err)),
		)
	} else {
		fmt.Fprintf(os.Stderr, "  %s  %s\n",
			stylePieceName.Render(fmt.Sprintf("[%-14s]", name)),
			styleDone.Render("done")+styleDim.Render(fmt.Sprintf("  (%d files)", fileCount)),
		)
	}
}

// PrintSummary renders the final file list in a lipgloss box.
func PrintSummary(outDir string, files []string, dryRun bool) {
	if len(files) == 0 {
		fmt.Println("No files generated.")
		return
	}

	sort.Strings(files)
	tree := buildTree(files)

	header := fmt.Sprintf("Generated %d files in %s", len(files), outDir)
	if dryRun {
		header = styleDryRun.Render("[DRY RUN] ") + fmt.Sprintf("Would generate %d files in %s", len(files), outDir)
	}

	fmt.Println()
	fmt.Println(header)
	fmt.Println(styleBox.Render(tree))
}

// PrintNextSteps prints actionable commands to run after generation.
func PrintNextSteps(cfg config.Config) {
	if cfg.DryRun {
		return
	}
	outDir := cfg.OutDir
	if outDir == "" {
		outDir = cfg.ProjectName
	}

	steps := []string{fmt.Sprintf("cd %s", outDir)}
	switch cfg.Language {
	case "typescript":
		steps = append(steps,
			"bun install",
			"cp .env.example .env   # fill in your values",
			"bun dev",
		)
	case "python":
		steps = append(steps,
			"python -m venv .venv && source .venv/bin/activate",
			"pip install -r requirements.txt",
			"cp .env.example .env   # fill in your values",
			"make dev",
		)
	default: // go
		steps = append(steps,
			"go mod tidy",
			"cp .env.example .env   # fill in your values",
			"make dev",
		)
	}

	fmt.Println()
	fmt.Println(styleDone.Render("Next steps:"))
	for _, s := range steps {
		fmt.Printf("  %s\n", styleDim.Render("$")+" "+s)
	}
	fmt.Println()
}

// buildTree formats a flat file list as an indented tree grouped by directory.
func buildTree(files []string) string {
	type node struct {
		dirs  []string
		files []string
	}
	dirs := map[string]*node{}
	var order []string

	for _, f := range files {
		dir := filepath.Dir(f)
		if dir == "." {
			dir = ""
		}
		if _, ok := dirs[dir]; !ok {
			dirs[dir] = &node{}
			order = append(order, dir)
		}
		dirs[dir].files = append(dirs[dir].files, filepath.Base(f))
	}

	var sb strings.Builder
	for _, dir := range order {
		n := dirs[dir]
		if dir != "" {
			sb.WriteString(styleDim.Render(dir+"/") + "\n")
		}
		for _, file := range n.files {
			indent := "  "
			if dir == "" {
				indent = ""
			}
			sb.WriteString(indent + file + "\n")
		}
	}
	return strings.TrimRight(sb.String(), "\n")
}
