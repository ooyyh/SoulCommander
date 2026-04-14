package distill

import (
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/ooyyh/SoulCommander/internal/domain"
	"github.com/ooyyh/SoulCommander/internal/textutil"
)

type Options struct {
	MaxSnippetsPerTheme int
}

type Distiller struct{}

func New() *Distiller {
	return &Distiller{}
}

type themeRule struct {
	Name     string
	Slug     string
	Keywords []string
}

var themeRules = []themeRule{
	{Name: "Writing", Slug: "writing", Keywords: []string{"写作", "文案", "邮件", "文章", "总结", "周报", "表达", "博客", "headline", "copy", "outline", "draft", "writing"}},
	{Name: "Coding", Slug: "coding", Keywords: []string{"代码", "编程", "review", "测试", "架构", "bug", "重构", "api", "函数", "模块", "go", "golang", "python", "engineering"}},
	{Name: "Planning", Slug: "planning", Keywords: []string{"计划", "项目", "排期", "优先级", "路线图", "需求", "milestone", "roadmap", "backlog", "strategy", "execution"}},
	{Name: "Research", Slug: "research", Keywords: []string{"分析", "研究", "调研", "判断", "决策", "风险", "证据", "投资", "compare", "evidence", "decision", "tradeoff"}},
	{Name: "General", Slug: "general"},
}

func (d *Distiller) Distill(corpus domain.Corpus, opts Options) domain.Distillation {
	maxPerTheme := opts.MaxSnippetsPerTheme
	if maxPerTheme < 1 {
		maxPerTheme = 12
	}

	snippets := make([]domain.DistilledSnippet, 0)
	sequence := 1

	for _, doc := range corpus.Documents {
		for _, block := range splitBlocks(doc.Content) {
			cleaned := textutil.NormalizeWhitespace(block)
			if len([]rune(cleaned)) < 10 {
				continue
			}

			theme := detectTheme(doc.Path, cleaned)
			snippets = append(snippets, domain.DistilledSnippet{
				ID:         fmt.Sprintf("S%03d", sequence),
				Kind:       classifyKind(cleaned),
				Theme:      theme.Slug,
				Summary:    summarize(cleaned, 160),
				Excerpt:    textutil.Shorten(cleaned, 240),
				SourcePath: doc.Path,
			})
			sequence++
		}
	}

	if len(snippets) == 0 && len(corpus.Documents) > 0 {
		doc := corpus.Documents[0]
		snippets = append(snippets, domain.DistilledSnippet{
			ID:         "S001",
			Kind:       domain.KindFact,
			Theme:      "general",
			Summary:    summarize(textutil.NormalizeWhitespace(doc.Content), 160),
			Excerpt:    textutil.Shorten(textutil.NormalizeWhitespace(doc.Content), 240),
			SourcePath: doc.Path,
		})
	}

	themeBuckets := make(map[string][]domain.DistilledSnippet)
	for _, snippet := range snippets {
		themeBuckets[snippet.Theme] = append(themeBuckets[snippet.Theme], snippet)
	}

	clusters := make([]domain.ThemeCluster, 0, len(themeBuckets))
	for _, rule := range themeRules {
		items := themeBuckets[rule.Slug]
		if len(items) == 0 {
			continue
		}
		if len(items) > maxPerTheme {
			items = items[:maxPerTheme]
		}
		clusters = append(clusters, domain.ThemeCluster{
			Name:     rule.Name,
			Slug:     rule.Slug,
			Snippets: items,
		})
	}

	sort.Slice(clusters, func(i, j int) bool {
		if len(clusters[i].Snippets) == len(clusters[j].Snippets) {
			return clusters[i].Name < clusters[j].Name
		}
		return len(clusters[i].Snippets) > len(clusters[j].Snippets)
	})

	return domain.Distillation{
		CreatedAt: time.Now().UTC(),
		Snippets:  snippets,
		Themes:    clusters,
	}
}

func splitBlocks(content string) []string {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	segments := strings.Split(content, "\n\n")
	blocks := make([]string, 0, len(segments))
	for _, segment := range segments {
		segment = strings.TrimSpace(segment)
		if segment == "" {
			continue
		}
		blocks = append(blocks, segment)
	}
	return blocks
}

func classifyKind(block string) domain.SnippetKind {
	lower := strings.ToLower(block)

	if strings.Contains(lower, "```") || containsAny(lower, "模板", "template", "example", "示例", "样例", "boilerplate") {
		return domain.KindArtifact
	}
	if looksLikeProcedure(lower) || containsAny(lower, "步骤", "流程", "清单", "checklist", "first", "then", "finally", "首先", "然后", "最后", "接着") {
		return domain.KindProcedure
	}
	if containsAny(lower, "偏好", "喜欢", "倾向", "避免", "不要", "必须", "应该", "prefer", "avoid", "never", "always", "must", "should") {
		return domain.KindPreference
	}
	if containsAny(lower, "风格", "语气", "口吻", "写法", "简洁", "克制", "专业", "tone", "voice", "style") {
		return domain.KindStyle
	}
	return domain.KindFact
}

func looksLikeProcedure(block string) bool {
	lines := strings.Split(block, "\n")
	matches := 0
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if len(line) >= 2 && unicode.IsDigit(rune(line[0])) && line[1] == '.' {
			matches++
			continue
		}
		if strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") {
			matches++
		}
	}
	return matches >= 2
}

func detectTheme(path, block string) themeRule {
	lower := strings.ToLower(path + "\n" + block)
	bestRule := themeRules[len(themeRules)-1]
	bestScore := 0

	for _, rule := range themeRules[:len(themeRules)-1] {
		score := 0
		for _, keyword := range rule.Keywords {
			if strings.Contains(lower, strings.ToLower(keyword)) {
				score++
			}
		}
		if score > bestScore {
			bestScore = score
			bestRule = rule
		}
	}

	return bestRule
}

func summarize(block string, maxRunes int) string {
	block = textutil.NormalizeWhitespace(block)
	for _, separator := range []string{"。", ".", "!", "？", "?"} {
		if idx := strings.Index(block, separator); idx > 0 {
			return textutil.Shorten(block[:idx+len(separator)], maxRunes)
		}
	}
	return textutil.Shorten(block, maxRunes)
}

func containsAny(s string, keywords ...string) bool {
	for _, keyword := range keywords {
		if strings.Contains(s, strings.ToLower(keyword)) {
			return true
		}
	}
	return false
}
