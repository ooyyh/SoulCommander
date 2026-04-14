package skill

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ooyyh/SoulCommander/internal/domain"
	"github.com/ooyyh/SoulCommander/internal/modes"
)

func TestGenerateWritesSkillPackage(t *testing.T) {
	outputDir := t.TempDir()
	req := modes.Request{
		OutputDir:         outputDir,
		CorpusName:        "Demo Corpus",
		MaxSkills:         2,
		MinThemeSnippets:  1,
		MaxSnippetsPerSet: 4,
		Distillation: domain.Distillation{
			CreatedAt: time.Date(2026, 4, 14, 10, 0, 0, 0, time.UTC),
			Snippets: []domain.DistilledSnippet{
				{ID: "S001", Kind: domain.KindPreference, Theme: "writing", Summary: "保持简洁。", Excerpt: "保持简洁。", SourcePath: "notes.md"},
				{ID: "S002", Kind: domain.KindProcedure, Theme: "writing", Summary: "先列提纲再成稿。", Excerpt: "先列提纲再成稿。", SourcePath: "notes.md"},
			},
			Themes: []domain.ThemeCluster{
				{
					Name: "Writing",
					Slug: "writing",
					Snippets: []domain.DistilledSnippet{
						{ID: "S001", Kind: domain.KindPreference, Theme: "writing", Summary: "保持简洁。", Excerpt: "保持简洁。", SourcePath: "notes.md"},
						{ID: "S002", Kind: domain.KindProcedure, Theme: "writing", Summary: "先列提纲再成稿。", Excerpt: "先列提纲再成稿。", SourcePath: "notes.md"},
					},
				},
			},
		},
	}

	if err := New().Generate(context.Background(), req); err != nil {
		t.Fatalf("generate skill package: %v", err)
	}

	for _, relativePath := range []string{
		"writing-skill/SKILL.md",
		"writing-skill/references/profile.md",
		"writing-skill/references/writing.md",
		"writing-skill/references/source-index.md",
		"manifest.json",
	} {
		fullPath := filepath.Join(outputDir, relativePath)
		if _, err := os.Stat(fullPath); err != nil {
			t.Fatalf("expected file %s: %v", fullPath, err)
		}
	}
}
