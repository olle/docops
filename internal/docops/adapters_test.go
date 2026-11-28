package docops

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseStandardObjectMirrorsOpenAPI(t *testing.T) {
	object := map[string]any{
		"openapi": "3.1.0",
		"info": map[string]any{
			"title":          "Greeting API",
			"version":        "1.2.3",
			"termsOfService": "https://example.com/terms",
			"contact":        map[string]any{"name": "Ada", "email": "ada@example.com", "url": "https://example.com"},
			"license":        map[string]any{"name": "MIT", "url": "https://opensource.org/licenses/MIT"},
		},
		"servers": []any{map[string]any{
			"url":         "https://api.example.com",
			"description": "Production",
			"variables": map[string]any{
				"region": map[string]any{"default": "eu", "enum": []any{"eu", "us"}},
			},
		}},
		"tags": []any{map[string]any{"name": "greetings"}},
		"paths": map[string]any{
			"/hello": map[string]any{
				"get": map[string]any{
					"operationId": "sayHello",
					"summary":     "Say hello",
					"parameters": []any{map[string]any{
						"name":     "name",
						"in":       "query",
						"required": true,
						"schema":   map[string]any{"type": "string"},
					}},
					"responses": map[string]any{
						"200": map[string]any{
							"description": "OK",
							"content": map[string]any{
								"application/json": map[string]any{
									"schema": map[string]any{
										"type":       "object",
										"properties": map[string]any{"message": map[string]any{"type": "string"}},
									},
								},
							},
						},
					},
				},
			},
		},
		"components": map[string]any{
			"schemas": map[string]any{"Greeting": map[string]any{"type": "object"}},
		},
		"x-docops": "kept",
	}

	doc := ParseStandardObject("api.yaml", object)
	if doc.Kind != OpenAPIKind || doc.SpecVersion != "3.1.0" {
		t.Errorf("kind/version = %q/%q, want openapi/3.1.0", doc.Kind, doc.SpecVersion)
	}
	if doc.Info.Title != "Greeting API" || doc.Info.Version != "1.2.3" || doc.Info.TermsOfService != "https://example.com/terms" {
		t.Errorf("info = %+v, want mirrored info", doc.Info)
	}
	if doc.Info.Contact == nil || doc.Info.Contact.Email != "ada@example.com" {
		t.Errorf("contact = %+v, want contact", doc.Info.Contact)
	}
	if doc.Info.License == nil || doc.Info.License.Name != "MIT" {
		t.Errorf("license = %+v, want license", doc.Info.License)
	}
	if len(doc.Servers) != 1 || doc.Servers[0].Variables["region"].Default != "eu" {
		t.Errorf("servers = %+v, want one server with region variable", doc.Servers)
	}
	if len(doc.Tags) != 1 || doc.Tags[0].Name != "greetings" {
		t.Errorf("tags = %+v, want greetings", doc.Tags)
	}
	if len(doc.Paths) != 1 || doc.Paths[0].Path != "/hello" {
		t.Fatalf("paths = %+v, want /hello", doc.Paths)
	}
	operation := doc.Paths[0].Get
	if operation == nil || operation.ID != "sayHello" || operation.Summary != "Say hello" {
		t.Fatalf("get operation = %+v, want sayHello", operation)
	}
	if len(operation.Parameters) != 1 || operation.Parameters[0].Name != "name" || !operation.Parameters[0].Required {
		t.Errorf("parameters = %+v, want required name", operation.Parameters)
	}
	response := operation.Responses["200"]
	if response.Description != "OK" {
		t.Errorf("response = %+v, want OK", response)
	}
	media := response.Content["application/json"]
	if media.Schema == nil || media.Schema.Properties["message"] == nil {
		t.Errorf("media schema = %+v, want message property", media.Schema)
	}
	if doc.Components.Schemas["Greeting"] == nil {
		t.Error("components schemas = nil, want Greeting")
	}
	if doc.Extensions["x-docops"] != "kept" {
		t.Errorf("extensions = %+v, want x-docops", doc.Extensions)
	}

	spec := SpecificationFromStandard(doc)
	if spec.Kind != OpenAPIKind || spec.Title != "Greeting API" || len(spec.Structure.Paths) != 1 || spec.Structure.Paths[0] != "/hello" {
		t.Errorf("projection = %+v, want OpenAPI with /hello", spec)
	}
	if len(spec.Structure.Methods) != 1 {
		t.Fatalf("methods = %+v, want one GET method", spec.Structure.Methods)
	}
	method := spec.Structure.Methods[0]
	if method.Name != "GET" || method.Path != "/hello" || method.OperationID != "sayHello" || method.Summary != "Say hello" {
		t.Errorf("method = %+v, want GET /hello sayHello", method)
	}
}

func TestParseStandardObjectMirrorsAsyncAPI(t *testing.T) {
	doc := ParseStandardObject("events.yaml", map[string]any{
		"asyncapi": "2.6.0",
		"info": map[string]any{
			"title":   "Events",
			"version": "1.0.0",
		},
		"servers": map[string]any{
			"production": map[string]any{"url": "mqtt://broker.example.com"},
		},
		"channels": map[string]any{
			"greetings": map[string]any{
				"description": "Greeting events",
				"messages": map[string]any{
					"Greeting": map[string]any{
						"payload": map[string]any{
							"type":       "object",
							"properties": map[string]any{"message": map[string]any{"type": "string"}},
						},
					},
				},
			},
		},
		"operations": map[string]any{
			"publishGreeting": map[string]any{"action": "send"},
		},
	})

	if doc.Kind != AsyncAPIKind || doc.SpecVersion != "2.6.0" {
		t.Errorf("kind/version = %q/%q, want asyncapi/2.6.0", doc.Kind, doc.SpecVersion)
	}
	if len(doc.Servers) != 1 || doc.Servers[0].URL != "mqtt://broker.example.com" {
		t.Errorf("servers = %+v, want production server", doc.Servers)
	}
	if len(doc.Channels) != 1 || doc.Channels[0].Name != "greetings" {
		t.Fatalf("channels = %+v, want greetings", doc.Channels)
	}
	message := doc.Channels[0].Messages["Greeting"]
	if message.Name != "Greeting" || message.Payload == nil || message.Payload.Properties["message"] == nil {
		t.Errorf("message = %+v, want Greeting payload", message)
	}
	if _, ok := doc.Operations["publishGreeting"]; !ok || len(doc.Operations) != 1 {
		t.Errorf("operations = %+v, want publishGreeting", doc.Operations)
	}

	spec := SpecificationFromStandard(doc)
	if len(spec.Structure.Channels) != 1 || spec.Structure.Channels[0] != "greetings" {
		t.Errorf("channels = %+v, want greetings", spec.Structure.Channels)
	}
	if len(spec.Structure.Operations) != 1 || spec.Structure.Operations[0] != "publishGreeting" {
		t.Errorf("operations = %+v, want publishGreeting", spec.Structure.Operations)
	}
}

func TestParseStandardObjectMirrorsJSONSchemaAndAvro(t *testing.T) {
	jsonSchema := ParseStandardObject("schema.json", map[string]any{
		"$schema":     "https://json-schema.org/draft/2020-12/schema",
		"$id":         "https://example.com/greeting.schema.json",
		"title":       "Greeting",
		"description": "A greeting",
		"type":        "object",
		"required":    []any{"message"},
		"properties": map[string]any{
			"message": map[string]any{"type": "string", "format": "email"},
		},
	})
	if jsonSchema.Kind != JSONSchemaKind || jsonSchema.SpecVersion != "2020-12" || jsonSchema.ID != "https://example.com/greeting.schema.json" {
		t.Errorf("json schema = %+v, want mirrored dialect and id", jsonSchema)
	}
	if jsonSchema.Schema == nil || jsonSchema.Schema.Properties["message"] == nil || jsonSchema.Schema.Properties["message"].Format != "email" {
		t.Errorf("schema = %+v, want message property", jsonSchema.Schema)
	}
	if got := len(SpecificationFromStandard(jsonSchema).Structure.Properties); got != 1 {
		t.Errorf("projected properties = %d, want 1", got)
	}

	avro := ParseStandardObject("greeting.avsc", map[string]any{
		"type":      "record",
		"name":      "Greeting",
		"namespace": "dev.docops.hello",
		"doc":       "A greeting",
		"fields": []any{
			map[string]any{"name": "message", "type": "string", "doc": "The message"},
		},
	})
	if avro.Kind != AvroKind || avro.ID != "dev.docops.hello.Greeting" {
		t.Errorf("avro = %+v, want qualified id", avro)
	}
	if len(avro.Fields) != 1 || avro.Fields[0].Name != "message" || avro.Fields[0].Type != "string" {
		t.Errorf("fields = %+v, want message:string", avro.Fields)
	}
	if got := SpecificationFromStandard(avro).Description; got != "A greeting" {
		t.Errorf("description = %q, want A greeting", got)
	}
}

func TestDefaultAdapterRegistryPreservesKindPrecedence(t *testing.T) {
	doc := ParseStandardObject("mixed.yaml", map[string]any{
		"asyncapi": "2.6.0",
		"openapi":  "3.1.0",
		"$schema":  "https://json-schema.org/draft/2020-12/schema",
		"type":     "record",
		"name":     "Thing",
	})
	if doc.Kind != AvroKind {
		t.Errorf("kind = %q, want avro", doc.Kind)
	}
}

func TestParseYAMLStandardDocumentMirrorsPaths(t *testing.T) {
	doc := ParseYAMLStandardDocument("api.yaml", []byte(`openapi: 3.1.0
info:
  title: API
  version: 1.0.0
paths:
  /hello:
    get:
      operationId: sayHello
      responses:
        "200":
          description: OK
`))
	if doc.Kind != OpenAPIKind || doc.Info.Title != "API" {
		t.Fatalf("document = %+v, want OpenAPI API", doc)
	}
	if len(doc.Paths) != 1 || doc.Paths[0].Get == nil || doc.Paths[0].Get.ID != "sayHello" {
		t.Fatalf("paths = %+v, want /hello get sayHello", doc.Paths)
	}
	response := doc.Paths[0].Get.Responses["200"]
	if response.Description != "OK" {
		t.Errorf("response = %+v, want OK", response)
	}
}

type customAdapter struct{}

func (customAdapter) Kind() Kind { return OpenAPIKind }

func (customAdapter) Detect(map[string]any) bool { return true }

func (customAdapter) Adapt(path string, _ map[string]any) StandardDocument {
	return StandardDocument{
		Source: path,
		Kind:   OpenAPIKind,
		Info:   Info{Title: "Custom"},
		Paths:  []PathItem{{Path: "/custom"}},
	}
}

func TestFileParserUsesInjectedAdapters(t *testing.T) {
	path := filepath.Join(t.TempDir(), "doc.json")
	if err := os.WriteFile(path, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	parser := FileParser{Adapters: NewAdapterRegistry(customAdapter{})}
	spec, err := parser.Parse(path)
	if err != nil {
		t.Fatal(err)
	}
	if spec.Kind != OpenAPIKind || spec.Title != "Custom" {
		t.Errorf("spec = %+v, want custom adapter output", spec)
	}
	if len(spec.Structure.Paths) != 1 || spec.Structure.Paths[0] != "/custom" {
		t.Errorf("paths = %+v, want /custom", spec.Structure.Paths)
	}
}
