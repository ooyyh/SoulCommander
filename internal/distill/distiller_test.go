package distill

import (
	"testing"

	"github.com/ooyyh/SoulCommander/internal/domain"
)

func TestDistillExtractsKindsAndThemes(t *testing.T) {
	corpus := domain.Corpus{
		Name: "demo",
		Documents: []domain.SourceDocument{
			{
				Path:    "notes.md",
				Content: "写作时保持简洁，避免空话。\n\n代码评审流程：\n1. 先确认行为风险\n2. 再检查测试覆盖\n\n语气要直接、克制，不绕弯。",
			},
		},
	}

	distillation := New().Distill(corpus, Options{MaxSnippetsPerTheme: 10})
	if len(distillation.Snippets) < 3 {
		t.Fatalf("expected at least 3 snippets, got %d", len(distillation.Snippets))
	}

	found := map[domain.SnippetKind]bool{}
	for _, snippet := range distillation.Snippets {
		found[snippet.Kind] = true
	}

	for _, kind := range []domain.SnippetKind{domain.KindPreference, domain.KindProcedure, domain.KindStyle} {
		if !found[kind] {
			t.Fatalf("expected to find snippet kind %s", kind)
		}
	}

	if len(distillation.Themes) == 0 {
		t.Fatal("expected at least one theme cluster")
	}
}
