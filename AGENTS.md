DocOps
======

DocOps is a lightweight, single-binary engineering workbench that brings documentation,
discovery and project intelligence directly into existing repositories. With no
installation ecosystem, infrastructure or repository restructuring, it makes engineering
knowledge accessible, navigable and actionable wherever the work happens.

## Principles

- Clear core, with commands that provide user capabilities
- Define abstractions in the core, then build capabilities on top of them
- Avoid external dependencies; use facades and adapters to avoid coupling

## Target architecture

There are 3 important pillars to the target architecture. They describe a goal, not the
current implementation.

### 1. A resource and knowledge model (target)

**Understand information.** A common internal representation of resources, identities,
relationships, provenance and metadata. Support heterogeneous formats without requiring
them to share a storage format.

### 2. Processing and capabilities (target)

**Work with information.** Discover, parse, resolve, validate, transform, analyse and
publish information through composable operations.

### 3. Workbench and execution (target)

**Make information useful.** CLI, interactive workbench and CI/CD all use the same
underlying engine, capabilities and contracts.

