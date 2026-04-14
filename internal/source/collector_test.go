package source

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadNormalizesHTML(t *testing.T) {
	root := t.TempDir()
	filePath := filepath.Join(root, "note.html")
	content := "<html><head><style>.x{color:red}</style></head><body><h1>Hello</h1><script>alert(1)</script><p>World</p></body></html>"
	if err := os.WriteFile(filePath, []byte(content), 0o644); err != nil {
		t.Fatalf("write html fixture: %v", err)
	}

	corpus, err := NewCollector().Load(root, "demo")
	if err != nil {
		t.Fatalf("load corpus: %v", err)
	}

	if len(corpus.Documents) != 1 {
		t.Fatalf("expected 1 document, got %d", len(corpus.Documents))
	}

	if corpus.Documents[0].Content != "Hello World" {
		t.Fatalf("unexpected normalized content: %q", corpus.Documents[0].Content)
	}
}
