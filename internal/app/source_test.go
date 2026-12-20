package app

import (
	"context"
	"errors"
	"testing"

	"github.com/olle/docops/internal/view"
)

type stubEngine struct {
	gotRoot  string
	gotName  string
	snapshot view.Snapshot
	err      error
}

func (e *stubEngine) Run(_ context.Context, root, name string) (view.Snapshot, error) {
	e.gotRoot = root
	e.gotName = name
	return e.snapshot, e.err
}

func TestSourceDelegatesToEngine(t *testing.T) {
	want := view.Snapshot{Greeting: "Hello World!"}
	eng := &stubEngine{snapshot: want}
	source := NewSourceWithEngine("/workspace", eng)

	got, err := source.Snapshot(context.Background())
	if err != nil {
		t.Fatalf("Snapshot() error = %v", err)
	}
	if eng.gotRoot != "/workspace" {
		t.Errorf("engine root = %q, want %q", eng.gotRoot, "/workspace")
	}
	if eng.gotName != DefaultName {
		t.Errorf("engine name = %q, want %q", eng.gotName, DefaultName)
	}
	if got.Greeting != want.Greeting {
		t.Errorf("Greeting = %q, want %q", got.Greeting, want.Greeting)
	}
}

func TestSourcePassesEngineError(t *testing.T) {
	want := errors.New("engine failed")
	source := NewSourceWithEngine("/workspace", &stubEngine{err: want})

	if _, err := source.Snapshot(context.Background()); !errors.Is(err, want) {
		t.Fatalf("Snapshot() error = %v, want %v", err, want)
	}
}
