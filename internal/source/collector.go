package source

import (
	"fmt"
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/ooyyh/SoulCommander/internal/domain"
)

type Collector struct{}

func NewCollector() *Collector {
	return &Collector{}
}

var supportedExtensions = map[string]string{
	".md":   "markdown",
	".txt":  "text",
	".html": "html",
	".htm":  "html",
	".json": "json",
	".yaml": "yaml",
	".yml":  "yaml",
}

var htmlNoisePatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?is)<script.*?</script>`),
	regexp.MustCompile(`(?is)<style.*?</style>`),
	regexp.MustCompile(`(?is)<[^>]+>`),
}

func (c *Collector) Load(root, name string) (domain.Corpus, error) {
	root = filepath.Clean(root)
	corpus := domain.Corpus{
		Name: name,
		Root: root,
	}

	if _, err := os.Stat(root); err != nil {
		return corpus, fmt.Errorf("inspect input dir: %w", err)
	}

	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if entry.IsDir() {
			switch entry.Name() {
			case ".git", ".idea", "dist":
				if path == root {
					return nil
				}
				return filepath.SkipDir
			}
			return nil
		}

		kind, ok := supportedExtensions[strings.ToLower(filepath.Ext(path))]
		if !ok {
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}

		payload, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		content := normalizeContent(kind, string(payload))
		if content == "" {
			return nil
		}

		relativePath, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}

		corpus.Documents = append(corpus.Documents, domain.SourceDocument{
			Path:       filepath.ToSlash(relativePath),
			Kind:       kind,
			Content:    content,
			Size:       info.Size(),
			ModifiedAt: info.ModTime(),
		})

		return nil
	})
	if err != nil {
		return corpus, fmt.Errorf("walk input dir: %w", err)
	}

	if len(corpus.Documents) == 0 {
		return corpus, fmt.Errorf("no supported corpus files found under %s", root)
	}

	return corpus, nil
}

func normalizeContent(kind, content string) string {
	if kind != "html" {
		return strings.TrimSpace(content)
	}

	cleaned := content
	for _, pattern := range htmlNoisePatterns {
		cleaned = pattern.ReplaceAllString(cleaned, " ")
	}
	cleaned = html.UnescapeString(cleaned)
	return strings.TrimSpace(strings.Join(strings.Fields(cleaned), " "))
}
