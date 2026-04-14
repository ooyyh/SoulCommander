package app

import (
	"context"
	"fmt"
	"sort"

	"github.com/ooyyh/SoulCommander/internal/distill"
	"github.com/ooyyh/SoulCommander/internal/modes"
	reportmode "github.com/ooyyh/SoulCommander/internal/modes/report"
	skillmode "github.com/ooyyh/SoulCommander/internal/modes/skill"
	"github.com/ooyyh/SoulCommander/internal/source"
)

type Config struct {
	Mode                string
	InputDir            string
	OutputDir           string
	CorpusName          string
	MaxSkills           int
	MaxSnippetsPerTheme int
	MinThemeSnippets    int
}

func DefaultConfig() Config {
	return Config{
		Mode:                "skill",
		InputDir:            "corpus",
		OutputDir:           "dist",
		CorpusName:          "SoulCommander Corpus",
		MaxSkills:           3,
		MaxSnippetsPerTheme: 12,
		MinThemeSnippets:    2,
	}
}

type Runner struct {
	collector *source.Collector
	distiller *distill.Distiller
	registry  *modes.Registry
}

func NewRunner() *Runner {
	registry := modes.NewRegistry()
	registry.MustRegister(skillmode.New())
	registry.MustRegister(reportmode.New())

	return &Runner{
		collector: source.NewCollector(),
		distiller: distill.New(),
		registry:  registry,
	}
}

func (r *Runner) Generate(ctx context.Context, cfg Config) error {
	if cfg.MaxSkills < 1 {
		return fmt.Errorf("max-skills must be at least 1")
	}
	if cfg.MaxSnippetsPerTheme < 1 {
		return fmt.Errorf("max-snippets must be at least 1")
	}
	if cfg.MinThemeSnippets < 1 {
		return fmt.Errorf("min-theme-snippets must be at least 1")
	}

	mode, ok := r.registry.Get(cfg.Mode)
	if !ok {
		return fmt.Errorf("unsupported mode %q", cfg.Mode)
	}

	corpus, err := r.collector.Load(cfg.InputDir, cfg.CorpusName)
	if err != nil {
		return err
	}

	distillation := r.distiller.Distill(corpus, distill.Options{
		MaxSnippetsPerTheme: cfg.MaxSnippetsPerTheme,
	})

	return mode.Generate(ctx, modes.Request{
		OutputDir:         cfg.OutputDir,
		CorpusName:        cfg.CorpusName,
		MaxSkills:         cfg.MaxSkills,
		MinThemeSnippets:  cfg.MinThemeSnippets,
		Corpus:            corpus,
		Distillation:      distillation,
		AvailableModes:    r.Modes(),
		SelectedMode:      cfg.Mode,
		MaxSnippetsPerSet: cfg.MaxSnippetsPerTheme,
	})
}

func (r *Runner) Modes() []string {
	names := r.registry.Names()
	sort.Strings(names)
	return names
}
