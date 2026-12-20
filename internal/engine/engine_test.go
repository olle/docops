package engine

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/olle/docops/internal/docops"
)

type stubFinder struct {
	paths []string
	calls int
}

func (f *stubFinder) Find(string) ([]string, error) {
	f.calls++
	return f.paths, nil
}

type stubSniffer struct {
	kinds map[string]docops.Kind
	errs  map[string]error
}

func (s stubSniffer) Detect(path string) (docops.Kind, error) {
	if err := s.errs[path]; err != nil {
		return docops.UnknownKind, err
	}
	return s.kinds[path], nil
}

type stubParser struct {
	docs map[string]docops.Specification
	errs map[string]error
}

func (p stubParser) Parse(path string) (docops.Specification, error) {
	if err := p.errs[path]; err != nil {
		return docops.Specification{}, err
	}
	return p.docs[path], nil
}

func TestRunConsolidatesDocuments(t *testing.T) {
	finder := &stubFinder{paths: []string{"openapi.yaml", "ignored.yaml"}}
	eng := &Engine{
		finder: finder,
		sniffer: stubSniffer{
			kinds: map[string]docops.Kind{
				"openapi.yaml": docops.OpenAPIKind,
				"ignored.yaml": docops.UnknownKind,
			},
		},
		parser: stubParser{
			docs: map[string]docops.Specification{
				"openapi.yaml": {
					Source:    "openapi.yaml",
					Kind:      docops.OpenAPIKind,
					Title:     "Greeting API",
					Structure: docops.Structure{Paths: []string{"/hello"}},
				},
			},
		},
	}

	snapshot, err := eng.Run(context.Background(), ".", "World")
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if snapshot.Greeting != "Hello World!" {
		t.Errorf("Greeting = %q, want %q", snapshot.Greeting, "Hello World!")
	}
	if len(snapshot.Documents) != 1 {
		t.Fatalf("Documents = %d, want 1", len(snapshot.Documents))
	}
	doc := snapshot.Documents[0]
	if doc.DisplayName != "Greeting API" {
		t.Errorf("DisplayName = %q, want %q", doc.DisplayName, "Greeting API")
	}
	if len(doc.Structure.Paths) != 1 || doc.Structure.Paths[0] != "/hello" {
		t.Errorf("Paths = %v, want [/hello]", doc.Structure.Paths)
	}
	if len(snapshot.Warnings) != 0 {
		t.Errorf("Warnings = %v, want none", snapshot.Warnings)
	}
}

func TestRunSurfacesProcessingWarnings(t *testing.T) {
	eng := &Engine{
		finder:  &stubFinder{paths: []string{"bad.yaml"}},
		sniffer: stubSniffer{kinds: map[string]docops.Kind{"bad.yaml": docops.AvroKind}},
		parser:  stubParser{errs: map[string]error{"bad.yaml": errors.New("boom")}},
	}

	snapshot, err := eng.Run(context.Background(), ".", "World")
	if err == nil {
		t.Fatal("Run() error = nil, want parse error")
	}
	if len(snapshot.Warnings) != 1 || !strings.Contains(snapshot.Warnings[0], "bad.yaml") {
		t.Errorf("Warnings = %v, want one mentioning bad.yaml", snapshot.Warnings)
	}
}

func TestRunHonorsCanceledContext(t *testing.T) {
	finder := &stubFinder{paths: []string{"doc.yaml"}}
	eng := &Engine{finder: finder}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	snapshot, err := eng.Run(ctx, ".", "World")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run() error = %v, want context.Canceled", err)
	}
	if finder.calls != 0 {
		t.Errorf("finder called %d times, want 0", finder.calls)
	}
	if len(snapshot.Documents) != 0 {
		t.Errorf("Documents = %v, want empty", snapshot.Documents)
	}
}
