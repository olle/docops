# Roadmap examples

This folder is a practical, runnable roadmap. Each numbered sub-folder captures a
step in how a project might evolve, and what DocOps can (or cannot yet) do at that
step.

The same logistics scenario is carried forward across steps so the difference between
steps is capability, not domain. The scenario is a logistics platform, event-driven,
with several bounded contexts. It starts with two: **Order Entry** (accepts customer
orders over HTTP and emits order lifecycle events) and **Customer Service** (serves
customer lookups for agents and consumes order context).

## How to use the roadmap

- Each step is a self-contained folder that can be run on its own.
- Early steps should work with today's tool; later steps may include artifacts that
  describe target capabilities and are explicit about what is not implemented yet.
- A step is "done" when the documented command/output matches the tool's behavior.

## Steps

### 01 - Inventory (works today)

**Goal:** capture the very first slice of the platform as a bare-bones system model.
Before contracts and schemas accumulate, there is a C4-style view that names the
system, its containers and the people who interact with it.

**What is in `01-inventory/`**

| File | Format | Role |
|---|---|---|
| `logistics.c4.yaml` | C4 (DocOps) | System/context view of the logistics platform, its containers and actors |

The model captures:

- **People:** Customer, Customer Service Agent.
- **System:** Logistics Platform.
- **Containers:** Order Entry API, Order Events, Customer Service API.
- **Relationships:** how people and containers interact (order placement, lookups,
  event publishing/consumption).

**What works today**

From `examples/roadmap/01-inventory/`:

```sh
docops -debug
docops -txt
```

DocOps discovers the C4 file, parses it into the shared model, and renders it as part
of the consolidated inventory.

**Intentionally missing (target capabilities)**

- No component-level detail yet (only system/container level).
- No contracts/schemas linked to the containers yet.
- No cross-document link resolution, validation, or ownership/provenance model.

### 02 - Linked (planned)

**Goal:** connect the same artifacts across formats so a person or tool can navigate
from architecture to contract to schema and back.

**Planned additions**

- Add `x-docops` links between C4 containers, OpenAPI/AsyncAPI operations, and
  schema/Avro payloads (same convention as `examples/linked-system/`).
- Show outgoing and incoming links ("described by", "exposes", "publishes", "uses").

**Target capability**

- Resolve `docops:` references into a workspace link graph.
- Render resolved/unresolved links in debug and workbench views.

### 03 - Validated (planned)

**Goal:** make the catalog trustworthy by checking rules that matter to the project.

**Planned additions**

- Expectations such as "every event channel has a payload schema", "every C4 container
  points to a contract", and "no unresolved links".
- A command/output that reports violations with source locations.

**Target capability**

- `validate`/`analyse` operations over the shared model and link graph.

### 04 - Published (planned)

**Goal:** make the same understanding available where people work.

**Planned additions**

- A stable published view (site/docs artifact) generated from the same engine output.
- A CI-friendly check that runs the same validations on change.

**Target capability**

- CLI, workbench and CI use the same engine, capabilities and contracts.