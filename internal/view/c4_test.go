package view

import (
	"strings"
	"testing"
)

func sampleC4Snapshot() Snapshot {
	return Snapshot{
		Greeting: "Hello Ada!",
		Documents: []Document{{
			Source:      "logistics.dsl",
			Kind:        "c4",
			KindLabel:   "C4",
			DisplayName: "Logistics Platform",
			Title:       "Logistics Platform",
			Description: "Inventory view.",
			C4: &C4Model{
				Elements: []C4Element{
					{ID: "customer", Name: "Customer", Description: "Places orders.", Kind: "person", Tags: []string{"Actor"}},
					{ID: "logistics-platform", Name: "Logistics Platform", Description: "Handles orders.", Kind: "softwareSystem"},
					{
						ID: "order-entry-api", Name: "Order Entry API", Description: "Accepts orders.",
						Technology: "OpenAPI 3.1", Kind: "container", ParentID: "logistics-platform",
						URL:   "https://example.com/orders",
						Links: []C4Link{{Rel: "exposes", Target: "docops:openapi://orders.yaml", Title: "Orders API"}},
					},
				},
				Relationships: []C4Relation{{
					From: "customer", To: "order-entry-api", Description: "Places orders", Technology: "HTTPS/JSON",
				}},
				Views: []C4View{{
					Key: "SystemContext", Kind: "systemContext", Scope: "logistics-platform",
					Title: "SystemContext", Description: "System context for the logistics platform.",
				}},
			},
		}},
	}
}

func TestC4InventoriesGroupsElements(t *testing.T) {
	inventories := C4Inventories(sampleC4Snapshot())
	if len(inventories) != 1 {
		t.Fatalf("inventories = %d, want 1", len(inventories))
	}
	got := inventories[0]
	if len(got.People) != 1 || got.People[0].ID != "customer" {
		t.Errorf("people = %+v, want customer", got.People)
	}
	if len(got.Systems) != 1 || got.Systems[0].ID != "logistics-platform" {
		t.Errorf("systems = %+v, want logistics-platform", got.Systems)
	}
	if len(got.Containers) != 1 || got.Containers[0].ParentID != "logistics-platform" {
		t.Errorf("containers = %+v, want order-entry-api in logistics-platform", got.Containers)
	}
	if len(got.Relationships) != 1 || len(got.Views) != 1 || got.Model == nil {
		t.Errorf("inventory = %+v, want relationships, views and model", got)
	}
}

func TestC4InventoryLines(t *testing.T) {
	inventories := C4Inventories(sampleC4Snapshot())
	lines := C4InventoryLines(inventories[0])
	want := []string{
		"Logistics Platform",
		"Inventory view.",
		"Views: SystemContext (systemContext): System context for the logistics platform.",
		"People:",
		"- Customer: Places orders.",
		"  tags: Actor",
		"Software systems:",
		"- Logistics Platform: Handles orders.",
		"Containers:",
		"- Order Entry API [OpenAPI 3.1]: Accepts orders.",
		"  url: https://example.com/orders",
		"  link: exposes -> docops:openapi://orders.yaml (Orders API)",
		"Relationships:",
		"- Customer -> Order Entry API: Places orders (HTTPS/JSON)",
	}
	if got := strings.Join(lines, "\n"); got != strings.Join(want, "\n") {
		t.Errorf("lines =\n%s\nwant\n%s", got, strings.Join(want, "\n"))
	}
}

func TestDebugIncludesStructuredC4Model(t *testing.T) {
	got := Debug(sampleC4Snapshot())
	for _, want := range []string{
		`views: ["SystemContext [systemContext] scope=\"logistics-platform\" \"System context for the logistics platform.\""]`,
		`kind="container" id="order-entry-api" name="Order Entry API" description="Accepts orders." parent="logistics-platform" technology="OpenAPI 3.1"`,
		`url="https://example.com/orders"`,
		`links=["exposes -> docops:openapi://orders.yaml"]`,
		`- from="customer" to="order-entry-api" description="Places orders" technology="HTTPS/JSON"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("Debug() = %q, want %q", got, want)
		}
	}
}

func TestC4InventoryLinesWithoutOptionalFields(t *testing.T) {
	inventory := C4Inventory{
		Title:  "Tiny",
		People: []C4Element{{ID: "user", Name: "User"}},
		Relationships: []C4Relation{{
			From: "user", To: "system", Description: "Uses",
		}},
	}
	lines := C4InventoryLines(inventory)
	want := "Tiny\nPeople:\n- User\nRelationships:\n- user -> system: Uses"
	if got := strings.Join(lines, "\n"); got != want {
		t.Errorf("lines = %q, want %q", got, want)
	}
}
