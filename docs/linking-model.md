# Linking model (design notes)

This document captures the direction for making DocOps navigate across specification formats, instead of treating each file as an isolated document.

Status: **design / example catalog**. The current implementation parses and renders per-document summaries; the AST + link graph described here is the intended next step.

## Goals

- Keep native format support first-class (OpenAPI, AsyncAPI, JSON Schema, Avro, and later C4).
- Build a per-document semantic AST/tree so elements inside a document can be addressed.
- Build a workspace link graph so documents and elements can reference each other.
- Allow users to navigate both ways (outgoing links and "referenced by") in rendered output and the TUI.

## Model: document AST + workspace graph

1. **Document AST (semantic, not YAML syntax)**
   - One tree per parsed document.
   - Nodes represent meaningful elements: document, server, path, operation, channel, message, schema/property, field, C4 person/system/container/component/relationship, etc.
   - Each node gets a stable ID, e.g. `doc:<source>#<pointer>`.

2. **Workspace graph**
   - Indexes all document trees in the scanned workspace.
   - Stores edges with: `from`, `to`, `rel`, `kind` (`structural`/`semantic`/`external`), and resolution status.
   - Unresolved targets are kept as unresolved edges (surfaced as warnings), not hard errors.

## Link forms

| Option | Example | Meaning | Use |
|---|---|---|---|
| Native in-format ref | `$ref: "#/components/schemas/Greeting"` | Structural reference/location | Existing JSON Schema / OpenAPI / AsyncAPI compatibility |
| URI/URL ref | `$ref: "./greeting.avsc"` or `https://.../schema.json#/Greeting` | Location + identity | Portable cross-file/cross-repo references |
| DocOps typed URI (proposed) | `docops:openapi://specs/orders.openapi.yaml#/paths/~1orders/get` | Explicit target kind + document + node | Precise cross-model addressing, including C4 <-> specs |
| Explicit semantic link (proposed) | `x-docops.links[].{rel,target,node}` | Relationship + target | Cross-model meaning (`exposes`, `described-by`, `depends-on`, ...) |

### Recommended combination

Use **#4 for semantics** and **#2/#3 for addressing**:

```yaml
x-docops:
  links:
    - rel: described-by
      target: docops:c4://architecture/system.c4.yaml#/containers/orders-api
      title: Orders API container
```

## DocOps URI shape (proposed)

```text
docops:<kind>://<doc-id-or-path>#<node-pointer>
```

- `<kind>`: `c4`, `openapi`, `asyncapi`, `jsonschema`, `avro` (extensible).
- `<doc-id-or-path>`: canonical document id (`$id`, AsyncAPI `id`, Avro qualified name) or a workspace-relative path.
- `#<node-pointer>`: optional node anchor (JSON-pointer-like path to an element).

Examples:

- `docops:openapi://examples/linked-system/orders.openapi.yaml#/paths/~1orders/post`
- `docops:asyncapi://urn:example:orders-events#/channels/ordersCreated`
- `docops:avro://dev.docops.orders.OrderCreated`
- `docops:c4://examples/linked-system/system.c4.yaml#/containers/orders-api`

Resolution precedence (planned):

1. Explicit node pointer / fragment
2. Canonical document id
3. Workspace-relative source path
4. Name/kind heuristic (low confidence; reported as ambiguous/unresolved)

## C4 <-> API/spec linking

C4 models describe architecture; OpenAPI/AsyncAPI/JSON Schema/Avro describe contracts. The link graph connects them.

| Direction | How | Example |
|---|---|---|
| C4 -> OpenAPI | C4 relationship/container link with `rel: exposes`, target is DocOps URI to OpenAPI doc or operation | container `orders-api` exposes `docops:openapi://examples/linked-system/orders.openapi.yaml` |
| C4 -> AsyncAPI | `rel: publishes` / `subscribes` / `exposes` to AsyncAPI doc/channel/operation | container `order-worker` publishes `docops:asyncapi://urn:example:orders-events#/channels/ordersCreated` |
| Spec -> C4 | `x-docops.links` (`described-by` / `implements` / `part-of`) pointing to C4 element | OpenAPI links to `docops:c4://examples/linked-system/system.c4.yaml#/containers/orders-api` |
| Spec -> Schema/Avro | normal `$ref`/URI ref, optionally typed as DocOps URI | AsyncAPI message payload ref to JSON Schema / Avro |

Because edges are stored in a graph, a link declared on one side can be shown as an incoming "Referenced by" link on the other side.

## Structurizr DSL encoding

C4 sources can be written in Structurizr DSL rather than DocOps C4 YAML. In DSL,
native `properties`, `tags` and `url` replace YAML-only `x-docops` blocks:

```hcl
container "Orders API" "Public HTTP API." "OpenAPI 3.1" {
    properties {
        "docops.id" "orders-api"
        "docops.link.1.rel" "exposes"
        "docops.link.1.target" "docops:openapi://specs/orders.openapi.yaml"
        "docops.link.1.title" "Orders HTTP API"
    }
}
```

- `docops.version` and `docops.id` on the workspace carry document metadata.
- `docops.id` on an element or relationship carries the stable identity used in
  `docops:<kind>://...#<node-pointer>` targets (DSL variables are local to a file).
- Indexed `docops.link.N.*` properties carry the same `rel` / `target` / `title` /
  `node` fields as `x-docops.links[]`.
- DocOps projects both YAML and DSL into the same normalized `x-docops` record on
  `StandardDocument.Extensions`, so link-graph resolution can be format-agnostic.

See [`examples/roadmap/01-inventory/logistics.dsl`](../examples/roadmap/01-inventory/logistics.dsl)
for a native DSL model.

## Compatibility rules

- Do not break native `$ref` behavior for JSON Schema / OpenAPI / AsyncAPI.
- Treat standard URI/relative refs as normal references.
- `docops:` URIs are a DocOps extension for resolution/navigation; prefer placing cross-model semantic links in `x-docops.links` (or adapter-normalized C4 link fields), not by replacing required native refs.
- `externalDocs.url` may also contain a resolvable URI/URL.
- Unknown targets produce unresolved edges/warnings, not parse failures.

## Example catalog

See [`examples/linked-system/`](../examples/linked-system/) for a small end-to-end catalog:

- `system.c4.yaml` - C4-style architecture model linking to contracts.
- `orders.openapi.yaml` - REST API, links back to C4 and to schemas.
- `orders.asyncapi.yaml` - event contract, links back to C4 and payload schema.
- `order.schema.json` - JSON Schema payload model.
- `order-created.avsc` - Avro event payload model.
