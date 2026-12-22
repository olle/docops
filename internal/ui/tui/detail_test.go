package tui

import (
	"strings"
	"testing"

	"github.com/olle/docops/internal/view"
)

func TestDetailContentIncludesC4Inventory(t *testing.T) {
	doc := view.Document{
		Source:      "logistics.dsl",
		Kind:        "c4",
		KindLabel:   "C4",
		DisplayName: "Logistics Platform",
		Description: "Inventory view.",
		C4: &view.C4Model{
			Elements: []view.C4Element{
				{ID: "customer", Name: "Customer", Kind: "person"},
				{ID: "orders-api", Name: "Orders API", Kind: "container", Technology: "OpenAPI 3.1"},
			},
			Relationships: []view.C4Relation{{From: "customer", To: "orders-api", Description: "Places orders"}},
			Views:         []view.C4View{{Key: "SystemContext", Kind: "systemContext"}},
		},
	}
	got := detailContent(doc)
	for _, want := range []string{
		"Architecture inventory:",
		"Logistics Platform",
		"Views: SystemContext (systemContext)",
		"People:\n- Customer",
		"Containers:\n- Orders API [OpenAPI 3.1]",
		"Relationships:\n- Customer -> Orders API: Places orders",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("detail = %q, want %q", got, want)
		}
	}
}
