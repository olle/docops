package text

import (
	"bytes"
	"strings"
	"testing"

	"github.com/olle/docops/internal/assets"
	"github.com/olle/docops/internal/view"
)

func TestHTMLRender(t *testing.T) {
	var buf bytes.Buffer
	snapshot := view.Snapshot{
		Greeting: "Ada & Bob",
		Documents: []view.Document{
			{Kind: "asyncapi", KindLabel: "AsyncAPI", DisplayName: "<Events>"},
		},
	}
	if err := (HTML{}).Render(&buf, snapshot); err != nil {
		t.Fatal(err)
	}

	want := "<!doctype html>\n" +
		`<html lang="en"><head><meta charset="utf-8"><title>Ada &amp; Bob</title><style>` +
		assets.CSS +
		`</style></head>` +
		`<body><main><h1>Ada &amp; Bob</h1><h2>Specifications</h2><ul><li><strong>AsyncAPI</strong>: &lt;Events&gt;</li></ul></main></body></html>` + "\n"
	if got := buf.String(); got != want {
		t.Errorf("HTML = %q, want %q", got, want)
	}
}

func TestHTMLRendersC4Inventory(t *testing.T) {
	var buf bytes.Buffer
	snapshot := view.Snapshot{
		Greeting: "Ada",
		Documents: []view.Document{{
			Kind: "c4", KindLabel: "C4", DisplayName: "Orders & Events",
			C4: &view.C4Model{
				Elements: []view.C4Element{
					{ID: "customer", Name: "Customer", Kind: "person", Description: "Places <orders>."},
					{ID: "orders-api", Name: "Orders API", Kind: "container", Technology: "OpenAPI 3.1"},
				},
				Relationships: []view.C4Relation{{From: "customer", To: "orders-api", Description: "Places orders"}},
				Views:         []view.C4View{{Key: "SystemContext", Kind: "systemContext"}},
			},
		}},
	}
	if err := (HTML{}).Render(&buf, snapshot); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	for _, want := range []string{
		"<h2>Architecture inventory</h2>",
		"<h3>Orders &amp; Events</h3>",
		"<h4>Views</h4><ul><li>SystemContext (systemContext)</li></ul>",
		"<h4>People</h4><ul><li>Customer: Places &lt;orders&gt;.</li></ul>",
		"<h4>Containers</h4><ul><li>Orders API [OpenAPI 3.1]</li></ul>",
		"<h4>Relationships</h4><ul><li>Customer -&gt; Orders API: Places orders</li></ul>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("HTML = %q, want %q", got, want)
		}
	}
}

func TestHTMLRenderWithoutSpecifications(t *testing.T) {
	var buf bytes.Buffer
	if err := (HTML{}).Render(&buf, view.Snapshot{Greeting: "Hello World!"}); err != nil {
		t.Fatal(err)
	}

	got := buf.String()
	if !strings.Contains(got, "<h1>Hello World!</h1>") {
		t.Errorf("HTML = %q, want H1 greeting", got)
	}
	if strings.Contains(got, "<h2>") || strings.Contains(got, "<ul>") {
		t.Errorf("HTML = %q, want no list without specifications", got)
	}
	if !strings.Contains(got, "<style>") || !strings.Contains(got, ":not(pre)>code") {
		t.Errorf("HTML = %q, want inlined, unescaped CSS", got)
	}
	if strings.Contains(got, `<link rel="stylesheet"`) {
		t.Errorf("HTML = %q, want no external stylesheet link", got)
	}
}
