package docops

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestStructurizrDSLRoadmapExample(t *testing.T) {
	path := filepath.Join("..", "..", "examples", "roadmap", "01-inventory", "logistics.dsl")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	object, err := ParseStructurizrDSLObject(data)
	if err != nil {
		t.Fatal(err)
	}
	doc := ParseStandardObject(path, object)
	if doc.Kind != C4Kind || doc.SpecVersion != "0.1" {
		t.Errorf("kind/version = %q/%q, want c4/0.1", doc.Kind, doc.SpecVersion)
	}
	if doc.ID != "docops:c4://examples/roadmap/01-inventory/logistics.dsl" {
		t.Errorf("id = %q, want workspace docops.id", doc.ID)
	}
	if doc.Info.Title != "Logistics Platform" {
		t.Errorf("title = %q, want Logistics Platform", doc.Info.Title)
	}
	if doc.Info.Description != "Initial inventory view of order entry and customer service bounded contexts." {
		t.Errorf("description = %q, want workspace description", doc.Info.Description)
	}
	spec := SpecificationFromStandard(doc)
	if spec.C4 == nil {
		t.Fatal("spec.C4 is nil, want structured C4 model")
	}
	if len(spec.C4.Views) != 2 || spec.C4.Views[0].Kind != "systemContext" || spec.C4.Views[0].Scope != "logistics-platform" {
		t.Errorf("views = %+v, want systemContext and container views scoped to logistics-platform", spec.C4.Views)
	}
	if len(spec.C4.Elements) != 6 {
		t.Fatalf("elements = %d, want 6", len(spec.C4.Elements))
	}
	var containers []string
	for _, elem := range spec.C4.Elements {
		if elem.Kind == "container" {
			if elem.ParentID != "logistics-platform" {
				t.Errorf("container %q parent = %q, want logistics-platform", elem.ID, elem.ParentID)
			}
			containers = append(containers, elem.ID+":"+elem.Technology)
		}
	}
	if !slices.Equal(containers, []string{"order-entry-api:OpenAPI 3.1", "order-events:AsyncAPI 3.0", "customer-service-api:OpenAPI 3.1"}) {
		t.Errorf("containers = %q, want ids with technologies", containers)
	}
	if len(spec.C4.Relationships) != 4 || spec.C4.Relationships[0].From != "customer" || spec.C4.Relationships[0].To != "order-entry-api" {
		t.Errorf("relationships = %+v, want resolved stable ids", spec.C4.Relationships)
	}
	wantElements := []string{
		"container:Customer Service API [OpenAPI 3.1]",
		"container:Order Entry API [OpenAPI 3.1]",
		"container:Order Events [AsyncAPI 3.0]",
		"person:Customer",
		"person:Customer Service Agent",
		"system:Logistics Platform",
	}
	if !slices.Equal(spec.Structure.Elements, wantElements) {
		t.Errorf("elements = %q, want %q", spec.Structure.Elements, wantElements)
	}
	wantRelationships := []string{
		"customer -> order-entry-api: Places orders (HTTPS/JSON)",
		"service-agent -> customer-service-api: Looks up customers (HTTPS/JSON)",
		"order-entry-api -> order-events: Publishes order lifecycle events (messaging)",
		"customer-service-api -> order-events: Consumes order events for customer context (messaging)",
	}
	if !slices.Equal(spec.Structure.Relationships, wantRelationships) {
		t.Errorf("relationships = %q, want %q", spec.Structure.Relationships, wantRelationships)
	}
}

func TestStructurizrDSLRetainsMetadataAndLinks(t *testing.T) {
	source := `// A comment before the workspace.
workspace "Orders Platform" "Linked architecture." {
    !identifiers hierarchical

    properties {
        "docops.version" "c4/0.1"
        "docops.id" "docops:c4://orders.dsl"
        "docops.link.1.rel" "documents"
        "docops.link.1.target" "docops:openapi://orders.openapi.yaml"
        "docops.link.1.title" "Orders API"
        "docops.link.2.rel" "publishes"
        "docops.link.2.target" "docops:asyncapi://urn:example:orders-events"
    }

    model {
        customer = person "Customer" "Places orders." "Actor"

        orders = softwareSystem "Orders System" "Handles orders." {
            ordersApi = container "Orders API" "HTTP API." "OpenAPI 3.1" "Contract" {
                url "https://example.com/orders"
                properties {
                    "docops.id" "orders-api"
                    "docops.link.1.rel" "exposes"
                    "docops.link.1.target" "docops:openapi://orders.openapi.yaml#/paths/~1orders/post"
                    "docops.link.1.title" "Create order"
                }
            }
        }

        customer -> orders.ordersApi "Places orders" "HTTPS/JSON" {
            properties {
                "docops.link.1.rel" "uses"
                "docops.link.1.target" "docops:openapi://orders.openapi.yaml#/paths/~1orders/post"
            }
        }
    }

    views {
        properties {
            "plantuml.url" "https://plantuml.com/plantuml"
        }
    }
}
`
	object, err := ParseStructurizrDSLObject([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	doc := ParseStandardObject("orders.dsl", object)
	if doc.Kind != C4Kind || doc.SpecVersion != "0.1" || doc.ID != "docops:c4://orders.dsl" {
		t.Fatalf("document = %+v, want c4/0.1 with docops id", doc)
	}
	parsed, ok := (DocOpsC4Parser{}).Parse(object)
	if !ok {
		t.Fatal("C4 parser rejected DSL object")
	}

	if len(parsed.Metadata.Links) != 2 || parsed.Metadata.Links[0].Rel != "documents" || parsed.Metadata.Links[1].Target != "docops:asyncapi://urn:example:orders-events" {
		t.Errorf("workspace links = %+v, want two ordered links", parsed.Metadata.Links)
	}
	if parsed.People[0].ID != "customer" || !slices.Equal(parsed.People[0].Metadata.Tags, []string{"Actor"}) {
		t.Errorf("person = %+v, want id and tags", parsed.People[0])
	}
	container := parsed.Systems[0].Containers[0]
	if container.ID != "orders-api" || container.Technology != "OpenAPI 3.1" || container.Metadata.URL != "https://example.com/orders" {
		t.Errorf("container = %+v, want id, technology and url", container)
	}
	if !slices.Equal(container.Metadata.Tags, []string{"Contract"}) {
		t.Errorf("container tags = %q, want Contract", container.Metadata.Tags)
	}
	if len(container.Metadata.Links) != 1 || container.Metadata.Links[0].Rel != "exposes" || container.Metadata.Links[0].Title != "Create order" {
		t.Errorf("container links = %+v, want exposes link", container.Metadata.Links)
	}
	if doc.C4 == nil || len(doc.C4.Elements) != 3 {
		t.Fatalf("C4 model = %+v, want 3 typed elements", doc.C4)
	}
	for _, elem := range doc.C4.Elements {
		if elem.ID == "orders-api" {
			if len(elem.Links) != 1 || elem.Links[0].Target != "docops:openapi://orders.openapi.yaml#/paths/~1orders/post" {
				t.Errorf("model element links = %+v, want exposes link", elem.Links)
			}
			if elem.Technology != "OpenAPI 3.1" || elem.ParentID != parsed.Systems[0].ID || elem.URL != "https://example.com/orders" {
				t.Errorf("model element = %+v, want technology, parent and url", elem)
			}
		}
	}
	if len(doc.C4.Relationships) != 1 || len(doc.C4.Relationships[0].Links) != 1 {
		t.Errorf("model relationships = %+v, want one link", doc.C4.Relationships)
	}
	if parsed.Relationships[0].From != "customer" || parsed.Relationships[0].To != "orders-api" {
		t.Errorf("relationship = %+v, want resolved stable ids", parsed.Relationships[0])
	}
	if len(parsed.Relationships[0].Metadata.Links) != 1 || parsed.Relationships[0].Metadata.Links[0].Target != "docops:openapi://orders.openapi.yaml#/paths/~1orders/post" {
		t.Errorf("relationship links = %+v, want uses link", parsed.Relationships[0].Metadata.Links)
	}

	ext := doc.Extensions["x-docops"].(map[string]any)
	if ext["id"] != "docops:c4://orders.dsl" {
		t.Errorf("extensions id = %v, want workspace id", ext["id"])
	}
	if _, ok := ext["properties"].(map[string]string)["plantuml.url"]; ok {
		t.Error("view properties leaked into workspace metadata")
	}
	elements := ext["elements"].(map[string]any)
	ordersAPI := elements["orders-api"].(map[string]any)
	if links := ordersAPI["links"].([]any); len(links) != 1 || links[0].(map[string]any)["rel"] != "exposes" {
		t.Errorf("extension element links = %v, want exposes", links)
	}
	relationships := ext["relationships"].([]any)
	if links := relationships[0].(map[string]any)["links"].([]any); len(links) != 1 {
		t.Errorf("extension relationship links = %v, want one link", links)
	}
}

func TestFileParserRoutesDSLExtension(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "model.dsl")
	content := `workspace "Tiny" "A tiny model." {
    model {
        customer = person "Customer" "Buys things."
        system = softwareSystem "System" "Sells things." {
            api = container "API" "HTTP." "OpenAPI 3.1" {
                properties {
                    "docops.id" "api"
                }
            }
        }
        customer -> system.api "Uses" "HTTPS"
    }
}
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	kind, err := (FileSniffer{}).Detect(path)
	if err != nil {
		t.Fatal(err)
	}
	if kind != C4Kind {
		t.Fatalf("sniffed kind = %q, want %q", kind, C4Kind)
	}
	spec, err := (FileParser{}).Parse(path)
	if err != nil {
		t.Fatal(err)
	}
	if spec.Kind != C4Kind || spec.Title != "Tiny" || spec.Description != "A tiny model." {
		t.Errorf("spec = %+v, want C4 Tiny", spec)
	}
	if !slices.Equal(spec.Structure.Relationships, []string{"customer -> api: Uses (HTTPS)"}) {
		t.Errorf("relationships = %q, want resolved ids", spec.Structure.Relationships)
	}
}
