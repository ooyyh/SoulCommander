package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ooyyh/SoulCommander/internal/app"
)

func main() {
	runner := app.NewRunner()
	if err := run(context.Background(), runner, os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, runner *app.Runner, args []string) error {
	if len(args) == 0 {
		printUsage(runner)
		return nil
	}

	switch args[0] {
	case "generate":
		return runGenerate(ctx, runner, args[1:])
	case "modes":
		for _, mode := range runner.Modes() {
			fmt.Println(mode)
		}
		return nil
	case "help", "-h", "--help":
		printUsage(runner)
		return nil
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runGenerate(ctx context.Context, runner *app.Runner, args []string) error {
	cfg := app.DefaultConfig()

	fs := flag.NewFlagSet("generate", flag.ContinueOnError)
	fs.SetOutput(os.Stdout)

	fs.StringVar(&cfg.Mode, "mode", cfg.Mode, "Generation mode. Available: "+strings.Join(runner.Modes(), ", "))
	fs.StringVar(&cfg.InputDir, "input", cfg.InputDir, "Input corpus directory")
	fs.StringVar(&cfg.OutputDir, "output", cfg.OutputDir, "Output directory for generated assets")
	fs.StringVar(&cfg.CorpusName, "name", cfg.CorpusName, "Human readable corpus name")
	fs.IntVar(&cfg.MaxSkills, "max-skills", cfg.MaxSkills, "Maximum number of skill packages to emit")
	fs.IntVar(&cfg.MaxSnippetsPerTheme, "max-snippets", cfg.MaxSnippetsPerTheme, "Maximum snippets to keep per theme")
	fs.IntVar(&cfg.MinThemeSnippets, "min-theme-snippets", cfg.MinThemeSnippets, "Minimum snippets required before a theme becomes its own skill")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if cfg.CorpusName == app.DefaultConfig().CorpusName {
		cfg.CorpusName = inferCorpusName(cfg.InputDir)
	}

	if err := runner.Generate(ctx, cfg); err != nil {
		return err
	}

	fmt.Printf("generated %s assets in %s\n", cfg.Mode, cfg.OutputDir)
	return nil
}

func inferCorpusName(inputDir string) string {
	base := filepath.Base(filepath.Clean(inputDir))
	if base == "." || base == string(filepath.Separator) || base == "" {
		return "SoulCommander Corpus"
	}

	base = strings.ReplaceAll(base, "-", " ")
	base = strings.ReplaceAll(base, "_", " ")
	return strings.TrimSpace(base)
}

func printUsage(runner *app.Runner) {
	fmt.Println("SoulCommander")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  soulcommander generate [flags]")
	fmt.Println("  soulcommander modes")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  soulcommander generate --input ./corpus --output ./dist --mode skill --name \"Zhang San Corpus\"")
	fmt.Println("  soulcommander generate --input ./corpus --output ./dist --mode report")
	fmt.Println()
	fmt.Printf("Available modes: %s\n", strings.Join(runner.Modes(), ", "))
}
