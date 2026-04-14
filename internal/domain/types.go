package domain

import "time"

type SourceDocument struct {
	Path       string
	Kind       string
	Content    string
	Size       int64
	ModifiedAt time.Time
}

type Corpus struct {
	Name      string
	Root      string
	Documents []SourceDocument
}

type SnippetKind string

const (
	KindFact       SnippetKind = "fact"
	KindProcedure  SnippetKind = "procedure"
	KindPreference SnippetKind = "preference"
	KindStyle      SnippetKind = "style"
	KindArtifact   SnippetKind = "artifact"
)

type DistilledSnippet struct {
	ID         string      `json:"id"`
	Kind       SnippetKind `json:"kind"`
	Theme      string      `json:"theme"`
	Summary    string      `json:"summary"`
	Excerpt    string      `json:"excerpt"`
	SourcePath string      `json:"source_path"`
}

type ThemeCluster struct {
	Name     string             `json:"name"`
	Slug     string             `json:"slug"`
	Snippets []DistilledSnippet `json:"snippets"`
}

type Distillation struct {
	CreatedAt time.Time          `json:"created_at"`
	Snippets  []DistilledSnippet `json:"snippets"`
	Themes    []ThemeCluster     `json:"themes"`
}
