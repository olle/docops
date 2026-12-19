# Linked system example

This example is a small, intentionally cross-linked catalog. It shows how DocOps can move beyond format silos by connecting architecture (C4) and contracts (OpenAPI/AsyncAPI/JSON Schema/Avro).

> Note: the `x-docops` links and `docops:` URIs in this folder are **design examples** for the linking model. The current CLI parses the native spec files, but does not resolve/render these semantic links yet.

## What is in here

| File | Format | Role | Links to |
|---|---|---|---|
| `system.c4.yaml` | C4-style (DocOps example) | System context/container view | OpenAPI, AsyncAPI, schema |
| `orders.openapi.yaml` | OpenAPI 3.1 | Synchronous HTTP API | C4 container, JSON Schema, AsyncAPI event |
| `orders.asyncapi.yaml` | AsyncAPI 3.0 | Asynchronous order events | C4 containers, JSON Schema, Avro |
| `order.schema.json` | JSON Schema | Order resource model | OpenAPI, C4 |
| `order-created.avsc` | Avro | Published event payload | AsyncAPI, C4 |

## Navigation intent

```text
system.c4.yaml (Orders API container)
  exposes      -> orders.openapi.yaml
  publishes    -> orders.asyncapi.yaml#/channels/ordersCreated

orders.openapi.yaml
  described-by -> system.c4.yaml#/containers/orders-api
  uses schema  -> order.schema.json
  related      -> orders.asyncapi.yaml

orders.asyncapi.yaml
  described-by -> system.c4.yaml#/containers/order-worker
  payload      -> order-created.avsc / order.schema.json

order.schema.json / order-created.avsc
  described-by -> owning spec / C4 element
```

## Link convention used

Native refs are kept where they already make sense (`$ref`). Cross-model links use:

```yaml
x-docops:
  id: <stable-doc-id>
  links:
    - rel: described-by
      target: docops:c4://examples/linked-system/system.c4.yaml#/containers/orders-api
      node: containers.orders-api   # optional, human-friendly anchor hint
      title: Orders API container
```

The `docops:` URI carries the target kind + document identity + optional node pointer. The `rel` carries meaning.
