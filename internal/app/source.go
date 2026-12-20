package app

import (
	"context"

	"github.com/olle/docops/internal/docops"
	"github.com/olle/docops/internal/engine"
	"github.com/olle/docops/internal/view"
)

var _ Engine = (*engine.Engine)(nil)

type Source struct {
	name   string
	root   string
	engine Engine
}

func NewSource(root string) *Source {
	return NewSourceWithAdapters(root, docops.DefaultAdapterRegistry())
}

func NewSourceWithAdapters(root string, adapters docops.AdapterRegistry) *Source {
	return NewSourceWithEngine(root, engine.NewWithAdapters(adapters))
}

func NewSourceWithEngine(root string, eng Engine) *Source {
	return &Source{
		name:   DefaultName,
		root:   root,
		engine: eng,
	}
}

func (s *Source) Snapshot(ctx context.Context) (view.Snapshot, error) {
	return s.engine.Run(ctx, s.root, s.name)
}

type FixedSource struct {
	snapshot view.Snapshot
}

func NewFixedSource(name string, documents []view.Document) FixedSource {
	return FixedSource{snapshot: view.Snapshot{
		Greeting:  "Hello " + name + "!",
		Documents: documents,
	}}
}

func (s FixedSource) Snapshot(context.Context) (view.Snapshot, error) {
	return s.snapshot, nil
}
