package skill

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/ooyyh/SoulCommander/internal/domain"
	"github.com/ooyyh/SoulCommander/internal/modes"
	"github.com/ooyyh/SoulCommander/internal/textutil"
)

type Generator struct{}

func New() *Generator {
	return &Generator{}
}

func (g *Generator) Name() string {
	return "skill"
}

type manifest struct {
	Mode        string          `json:"mode"`
	CorpusName  string          `json:"corpus_name"`
	GeneratedAt string          `json:"generated_at"`
	Skills      []manifestSkill `json:"skills"`
}

type manifestSkill struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Slug string `json:"slug"`
}

func (g *Generator) Generate(ctx context.Context, req modes.Request) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if err := os.MkdirAll(req.OutputDir, 0o755); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}

	clusters := selectClusters(req)
	profile := selectProfileSnippets(req.Distillation.Snippets, req.MaxSnippetsPerSet)
	manifestData := manifest{
		Mode:        g.Name(),
		CorpusName:  req.CorpusName,
		GeneratedAt: req.Distillation.CreatedAt.Format("2006-01-02T15:04:05Z"),
		Skills:      make([]manifestSkill, 0, len(clusters)),
	}

	for _, cluster := range clusters {
		if err := ctx.Err(); err != nil {
			return err
		}

		skillDir := filepath.Join(req.OutputDir, cluster.Slug+"-skill")
		referencesDir := filepath.Join(skillDir, "references")
		if err := os.MkdirAll(referencesDir, 0o755); err != nil {
			return fmt.Errorf("create references dir: %w", err)
		}

		skillName := fmt.Sprintf("%s %s", req.CorpusName, cluster.Name)
		skillFile := filepath.Join(skillDir, "SKILL.md")
		profileFile := filepath.Join(referencesDir, "profile.md")
		themeFile := filepath.Join(referencesDir, cluster.Slug+".md")
		sourceIndexFile := filepath.Join(referencesDir, "source-index.md")

		if err := os.WriteFile(skillFile, []byte(buildSkillMarkdown(skillName, req.CorpusName, cluster)), 0o644); err != nil {
			return fmt.Errorf("write skill markdown: %w", err)
		}
		if err := os.WriteFile(profileFile, []byte(buildProfileMarkdown(profile)), 0o644); err != nil {
			return fmt.Errorf("write profile reference: %w", err)
		}
		if err := os.WriteFile(themeFile, []byte(buildThemeMarkdown(cluster)), 0o644); err != nil {
			return fmt.Errorf("write theme reference: %w", err)
		}
		if err := os.WriteFile(sourceIndexFile, []byte(buildSourceIndexMarkdown(cluster, profile)), 0o644); err != nil {
			return fmt.Errorf("write source index: %w", err)
		}

		manifestData.Skills = append(manifestData.Skills, manifestSkill{
			Name: skillName,
			Path: filepath.ToSlash(filepath.Join(filepath.Base(req.OutputDir), cluster.Slug+"-skill")),
			Slug: cluster.Slug,
		})
	}

	payload, err := json.MarshalIndent(manifestData, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal manifest: %w", err)
	}

	manifestPath := filepath.Join(req.OutputDir, "manifest.json")
	if err := os.WriteFile(manifestPath, payload, 0o644); err != nil {
		return fmt.Errorf("write manifest: %w", err)
	}

	return nil
}

func selectClusters(req modes.Request) []domain.ThemeCluster {
	themes := slices.Clone(req.Distillation.Themes)
	sort.Slice(themes, func(i, j int) bool {
		if len(themes[i].Snippets) == len(themes[j].Snippets) {
			return themes[i].Name < themes[j].Name
		}
		return len(themes[i].Snippets) > len(themes[j].Snippets)
	})

	selected := make([]domain.ThemeCluster, 0, req.MaxSkills)
	for _, theme := range themes {
		if len(theme.Snippets) < req.MinThemeSnippets {
			continue
		}
		selected = append(selected, theme)
		if len(selected) == req.MaxSkills {
			return selected
		}
	}

	if len(selected) > 0 {
		return selected
	}
	if len(themes) > 0 {
		return []domain.ThemeCluster{themes[0]}
	}

	return []domain.ThemeCluster{
		{
			Name: "General",
			Slug: "general",
		},
	}
}

func selectProfileSnippets(snippets []domain.DistilledSnippet, maxItems int) []domain.DistilledSnippet {
	if maxItems < 1 {
		maxItems = 6
	}

	result := make([]domain.DistilledSnippet, 0, maxItems)
	for _, snippet := range snippets {
		if snippet.Kind != domain.KindPreference && snippet.Kind != domain.KindStyle {
			continue
		}
		result = append(result, snippet)
		if len(result) == maxItems {
			return result
		}
	}

	if len(result) > 0 {
		return result
	}
	if len(snippets) > maxItems {
		return snippets[:maxItems]
	}
	return snippets
}

func buildSkillMarkdown(skillName, corpusName string, cluster domain.ThemeCluster) string {
	description := buildDescription(corpusName, cluster)
	var b strings.Builder

	b.WriteString("---\n")
	fmt.Fprintf(&b, "name: %s\n", strconv.Quote(skillName))
	fmt.Fprintf(&b, "description: %s\n", strconv.Quote(description))
	b.WriteString("---\n\n")
	b.WriteString("# Workflow\n\n")
	b.WriteString("1. Clarify the user's objective, output shape, and hard constraints before drafting.\n")
	b.WriteString("2. Read `references/profile.md` for cross-cutting preferences and style cues distilled from the corpus.\n")
	fmt.Fprintf(&b, "3. Read `references/%s.md` for theme-specific procedures, facts, and examples.\n", cluster.Slug)
	b.WriteString("4. Reuse the preserved preferences and procedures before inventing new tone or process.\n")
	b.WriteString("5. If evidence conflicts or feels thin, surface the uncertainty and point back to `references/source-index.md`.\n\n")
	b.WriteString("# Resources\n\n")
	b.WriteString("- `references/profile.md`: stable preferences and style notes that apply across the corpus.\n")
	fmt.Fprintf(&b, "- `references/%s.md`: distilled %s-specific notes grouped by snippet kind.\n", cluster.Slug, strings.ToLower(cluster.Name))
	b.WriteString("- `references/source-index.md`: source traceability for every snippet id kept in this skill.\n")

	return b.String()
}

func buildDescription(corpusName string, cluster domain.ThemeCluster) string {
	switch cluster.Slug {
	case "writing":
		return fmt.Sprintf("Distilled writing workflow and preferences derived from the %s corpus. Use when Codex needs to draft, revise, critique, or outline writing in this person's style with evidence-backed references.", corpusName)
	case "coding":
		return fmt.Sprintf("Distilled coding workflow and engineering preferences derived from the %s corpus. Use when Codex needs to implement, review, refactor, or test code using this person's recurring standards and habits.", corpusName)
	case "planning":
		return fmt.Sprintf("Distilled planning workflow derived from the %s corpus. Use when Codex needs to break down projects, sequence work, prioritize tradeoffs, or turn rough intent into an execution plan in this person's style.", corpusName)
	case "research":
		return fmt.Sprintf("Distilled research and judgment workflow derived from the %s corpus. Use when Codex needs to compare options, reason about risks, or present evidence-led analysis that matches this person's recurring decision patterns.", corpusName)
	default:
		return fmt.Sprintf("Distilled workflow and preferences derived from the %s corpus. Use when Codex needs to reproduce this person's recurring decision rules, style, and operating habits for related tasks.", corpusName)
	}
}

func buildProfileMarkdown(snippets []domain.DistilledSnippet) string {
	var b strings.Builder

	b.WriteString("# Profile\n\n")
	if len(snippets) == 0 {
		b.WriteString("No stable profile snippets were detected yet.\n")
		return b.String()
	}

	b.WriteString("These notes capture cross-cutting preferences and style cues that appeared repeatedly enough to keep around.\n\n")
	for _, snippet := range snippets {
		fmt.Fprintf(&b, "- `%s` [%s] %s\n", snippet.ID, snippet.Kind, snippet.Summary)
	}

	return b.String()
}

func buildThemeMarkdown(cluster domain.ThemeCluster) string {
	var b strings.Builder
	b.WriteString("# " + cluster.Name + "\n\n")
	b.WriteString("Theme-specific notes distilled from source material.\n\n")

	order := []domain.SnippetKind{
		domain.KindProcedure,
		domain.KindPreference,
		domain.KindStyle,
		domain.KindFact,
		domain.KindArtifact,
	}

	grouped := make(map[domain.SnippetKind][]domain.DistilledSnippet)
	for _, snippet := range cluster.Snippets {
		grouped[snippet.Kind] = append(grouped[snippet.Kind], snippet)
	}

	for _, kind := range order {
		items := grouped[kind]
		if len(items) == 0 {
			continue
		}
		fmt.Fprintf(&b, "## %s\n\n", strings.Title(string(kind)))
		for _, item := range items {
			fmt.Fprintf(&b, "- `%s` %s\n", item.ID, item.Summary)
		}
		b.WriteString("\n")
	}

	return b.String()
}

func buildSourceIndexMarkdown(cluster domain.ThemeCluster, profile []domain.DistilledSnippet) string {
	var b strings.Builder
	b.WriteString("# Source Index\n\n")
	b.WriteString("Keep this file as the traceability layer between distilled rules and raw corpus material.\n\n")

	seen := make(map[string]bool)
	items := make([]domain.DistilledSnippet, 0, len(profile)+len(cluster.Snippets))
	items = append(items, profile...)
	items = append(items, cluster.Snippets...)

	for _, item := range items {
		if seen[item.ID] {
			continue
		}
		seen[item.ID] = true
		fmt.Fprintf(&b, "- `%s` [%s/%s] `%s`\n", item.ID, item.Theme, item.Kind, item.SourcePath)
		fmt.Fprintf(&b, "  %s\n", textutil.Shorten(item.Excerpt, 220))
	}

	return b.String()
}
