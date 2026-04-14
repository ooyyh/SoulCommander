package modes

import (
	"context"
	"fmt"
	"sort"

	"github.com/ooyyh/SoulCommander/internal/domain"
)

type Request struct {
	OutputDir         string
	CorpusName        string
	MaxSkills         int
	MinThemeSnippets  int
	SelectedMode      string
	MaxSnippetsPerSet int
	AvailableModes    []string
	Corpus            domain.Corpus
	Distillation      domain.Distillation
}

type Generator interface {
	Name() string
	Generate(ctx context.Context, req Request) error
}

type Registry struct {
	generators map[string]Generator
}

func NewRegistry() *Registry {
	return &Registry{generators: make(map[string]Generator)}
}

func (r *Registry) Register(generator Generator) error {
	name := generator.Name()
	if name == "" {
		return fmt.Errorf("generator name cannot be empty")
	}
	if _, exists := r.generators[name]; exists {
		return fmt.Errorf("generator %q already registered", name)
	}
	r.generators[name] = generator
	return nil
}

func (r *Registry) MustRegister(generator Generator) {
	if err := r.Register(generator); err != nil {
		panic(err)
	}
}

func (r *Registry) Get(name string) (Generator, bool) {
	generator, ok := r.generators[name]
	return generator, ok
}

func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.generators))
	for name := range r.generators {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
