package report

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ooyyh/SoulCommander/internal/modes"
)

type Generator struct{}

func New() *Generator {
	return &Generator{}
}

func (g *Generator) Name() string {
	return "report"
}

func (g *Generator) Generate(ctx context.Context, req modes.Request) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if err := os.MkdirAll(req.OutputDir, 0o755); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}

	reportPath := filepath.Join(req.OutputDir, "distillation-report.md")
	jsonPath := filepath.Join(req.OutputDir, "distillation-report.json")

	if err := os.WriteFile(reportPath, []byte(buildMarkdownReport(req)), 0o644); err != nil {
		return fmt.Errorf("write markdown report: %w", err)
	}

	payload, err := json.MarshalIndent(req.Distillation, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal json report: %w", err)
	}
	if err := os.WriteFile(jsonPath, payload, 0o644); err != nil {
		return fmt.Errorf("write json report: %w", err)
	}

	return nil
}

func buildMarkdownReport(req modes.Request) string {
	var b strings.Builder

	b.WriteString("# Distillation Report\n\n")
	fmt.Fprintf(&b, "- Corpus: %s\n", req.CorpusName)
	fmt.Fprintf(&b, "- Documents: %d\n", len(req.Corpus.Documents))
	fmt.Fprintf(&b, "- Snippets: %d\n", len(req.Distillation.Snippets))
	fmt.Fprintf(&b, "- Themes: %d\n\n", len(req.Distillation.Themes))

	for _, theme := range req.Distillation.Themes {
		fmt.Fprintf(&b, "## %s\n\n", theme.Name)
		fmt.Fprintf(&b, "- Slug: `%s`\n", theme.Slug)
		fmt.Fprintf(&b, "- Snippets: %d\n\n", len(theme.Snippets))

		for _, snippet := range theme.Snippets {
			fmt.Fprintf(&b, "- `%s` [%s] %s\n", snippet.ID, snippet.Kind, snippet.Summary)
		}
		b.WriteString("\n")
	}

	return b.String()
}
