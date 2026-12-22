package text

import (
	"bytes"
	"strings"
	"testing"

	"github.com/olle/docops/internal/view"
)

func TestMarkdownRender(t *testing.T) {
	var buf bytes.Buffer
	snapshot := view.Snapshot{
		Greeting: "Ada & Bob",
		Documents: []view.Document{
			{Kind: "asyncapi", KindLabel: "AsyncAPI", DisplayName: "<Events> *beta*"},
			{Kind: "openapi", KindLabel: "OpenAPI", DisplayName: "Plain"},
		},
	}
	if err := (Markdown{}).Render(&buf, snapshot); err != nil {
		t.Fatal(err)
	}

	want := `# Ada & Bob

## Specifications

- AsyncAPI: \<Events\> \*beta\*
- OpenAPI: Plain
`
	if got := buf.String(); got != want {
		t.Errorf("Markdown = %q, want %q", got, want)
	}
}

func TestMarkdownRendersC4Inventory(t *testing.T) {
	var buf bytes.Buffer
	snapshot := view.Snapshot{
		Greeting: "Ada",
		Documents: []view.Document{{
			Kind: "c4", KindLabel: "C4", DisplayName: "Logistics Platform",
			C4: &view.C4Model{
				Elements: []view.C4Element{
					{ID: "customer", Name: "Customer", Kind: "person"},
					{ID: "orders-api", Name: "Orders API", Kind: "container", Technology: "OpenAPI 3.1"},
				},
				Relationships: []view.C4Relation{{From: "customer", To: "orders-api", Description: "Places orders"}},
				Views:         []view.C4View{{Key: "SystemContext", Kind: "systemContext"}},
			},
		}},
	}
	if err := (Markdown{}).Render(&buf, snapshot); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	for _, want := range []string{
		"## Architecture inventory",
		"### Logistics Platform",
		"- SystemContext (systemContext)",
		"- Customer",
		`- Orders API \[OpenAPI 3.1\]`,
		`- Customer -\> Orders API: Places orders`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("Markdown = %q, want %q", got, want)
		}
	}
}

func TestMarkdownRenderWithoutSpecifications(t *testing.T) {
	var buf bytes.Buffer
	if err := (Markdown{}).Render(&buf, view.Snapshot{Greeting: "Hello World!"}); err != nil {
		t.Fatal(err)
	}
	if got, want := buf.String(), "# Hello World!\n"; got != want {
		t.Errorf("Markdown = %q, want %q", got, want)
	}
}
