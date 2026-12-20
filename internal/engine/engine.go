// Package engine provides the shared processing engine used by DocOps modes.
package engine

import (
	"context"

	"github.com/olle/docops/internal/docops"
	"github.com/olle/docops/internal/view"
)

// Engine discovers, parses and consolidates documents in a workspace. It is the
// single processing capability shared by the CLI, the interactive workbench and
// other modes.
type Engine struct {
	finder  docops.Finder
	sniffer docops.Sniffer
	parser  docops.Parser
}

// New builds an engine with the default adapters and discovery strategy.
func New() *Engine {
	return NewWithAdapters(docops.DefaultAdapterRegistry())
}

// NewWithAdapters builds an engine with a custom adapter registry.
func NewWithAdapters(adapters docops.AdapterRegistry) *Engine {
	return &Engine{
		finder:  docops.GlobFinder{},
		sniffer: docops.FileSniffer{},
		parser:  docops.FileParser{Adapters: adapters},
	}
}

// Run processes the workspace at root and returns the consolidated snapshot
// that modes present or work with. Name is used for the snapshot greeting.
func (e *Engine) Run(ctx context.Context, root, name string) (view.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return view.Snapshot{}, err
	}
	catalog, err := docops.Collect(root, e.finder, e.sniffer, e.parser)
	snapshot := view.NewSnapshot(name, catalog, err)
	if ctx.Err() != nil {
		return snapshot, ctx.Err()
	}
	return snapshot, err
}
