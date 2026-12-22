package text

import (
	"bytes"
	"strings"
	"testing"

	"github.com/olle/docops/internal/view"
)

func TestPlainTextRender(t *testing.T) {
	var buf bytes.Buffer
	snapshot := view.Snapshot{
		Greeting: "Hello Ada!",
		Documents: []view.Document{
			{Kind: "asyncapi", KindLabel: "AsyncAPI", DisplayName: "Events API"},
		},
	}
	if err := (PlainText{}).Render(&buf, snapshot); err != nil {
		t.Fatal(err)
	}
	want := "Hello Ada!\n\nSpecifications:\n- AsyncAPI: Events API\n"
	if got := buf.String(); got != want {
		t.Errorf("plain text = %q, want %q", got, want)
	}
}

func TestPlainTextRendersC4Inventory(t *testing.T) {
	var buf bytes.Buffer
	snapshot := view.Snapshot{
		Greeting: "Hello Ada!",
		Documents: []view.Document{{
			Kind: "c4", KindLabel: "C4", DisplayName: "Logistics Platform",
			Description: "Inventory view.",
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
	if err := (PlainText{}).Render(&buf, snapshot); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	for _, want := range []string{
		"Architecture inventory:\n\nLogistics Platform\nInventory view.\n",
		"Views: SystemContext (systemContext)",
		"People:\n- Customer",
		"Containers:\n- Orders API [OpenAPI 3.1]",
		"Relationships:\n- Customer -> Orders API: Places orders",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("plain text = %q, want %q", got, want)
		}
	}
}

func TestPlainTextRenderWithoutSpecifications(t *testing.T) {
	var buf bytes.Buffer
	if err := (PlainText{}).Render(&buf, view.Snapshot{Greeting: "Hello World!"}); err != nil {
		t.Fatal(err)
	}
	if got, want := buf.String(), "Hello World!\n"; got != want {
		t.Errorf("plain text = %q, want %q", got, want)
	}
}

func TestFallbackRendersNoANSI(t *testing.T) {
	var buf bytes.Buffer
	snapshot := view.Snapshot{
		Greeting: "Hello Ada!",
		Documents: []view.Document{
			{Kind: "asyncapi", KindLabel: "AsyncAPI", DisplayName: "Events API"},
		},
	}
	if err := Fallback(&buf, snapshot); err != nil {
		t.Fatal(err)
	}
	want := "Hello Ada!\n\nSpecifications:\n  * AsyncAPI: Events API\n\nq: quit\n"
	if got := buf.String(); got != want {
		t.Errorf("fallback = %q, want %q", got, want)
	}
}

func TestDebugRender(t *testing.T) {
	var buf bytes.Buffer
	snapshot := view.Snapshot{Greeting: "Hello World!"}
	if err := (Debug{}).Render(&buf, snapshot); err != nil {
		t.Fatal(err)
	}
	if got, want := buf.String(), "catalog:\n  count: 0\n"; got != want {
		t.Errorf("debug = %q, want %q", got, want)
	}
}
