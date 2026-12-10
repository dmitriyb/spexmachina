# The spec format

A spec directory is a JSON skeleton with markdown content leaves. The JSON is
machine-readable and carries structure and identity; the markdown is
human-readable and carries prose. The merkle tree hashes both.

The authoritative definitions are the JSON Schemas in `schema/` —
`project.schema.json`, `module.schema.json`, `journal-line.schema.json` and
`drift.schema.json`. `spex validate` enforces them. This document explains
what the fields mean and why they are shaped that way.

## Layout

```
spec/
├── project.json          required — the root
├── claims.json           optional — the project's units
├── proposals/            why each change was made
└── <module>/
    ├── module.json       one per declared module
    ├── claims.json       optional — the module's units
    └── *.md              content leaves referenced by `content` fields
.spex/
├── snapshot.json         generated — the merkle baseline, written by ingest
└── history.jsonl         generated — the task journal, appended by ingest
```

Only `project.json`, an optional `profile.json`, the optional `claims.json`
files and the module directories `project.json` declares are authored — by hand, or through the authoring
commands (`spex node`, `spex edge`, `spex leaf`, `spex migrate`, see
[`commands.md`](commands.md#authoring)), which write the same files and refuse
what `spex validate` would reject. The two files under `.spex/` are created by
`spex init`, written by `spex ingest`, committed to git, and never edited
directly — see [`architecture.md`](architecture.md).

## The profile

`spec/profile.json`, when present, declares the node taxonomy: each type's
name, plural array key, scope, fields (kind, requiredness, hash participation,
enumerations, and for reference kinds the permitted targets and cardinality),
whether it carries a content leaf, the coverage chains, the plan-relevant
types, and what refresh may absorb. Absent, the built-in default applies — the
five types this document describes, and `claim`, the unit type ([Units](#units)). `spex profile show` prints the resolved
profile either way.

The document declares `profile_version`. Version 2 adds two per-type
conventions for content-bearing types, which the authoring commands read:

| Field | Purpose |
|---|---|
| `content_prefix` | The filename prefix a new node's leaf gets — `arch_`, `flow_`, `test_` under the default profile — joined to a slug of the node name |
| `leaf_sections` | The ordered `##` headings a scaffolded leaf of that type carries; empty means none |

Version 3 adds the unit declarations, each a declaration the binary reads so
that no consumer names a type:

| Key | Where | Purpose |
|---|---|---|
| `ordered` | node type | The type's content leaf is the order of the units it owns and lists. The default profile marks component, `data_flow` and `test_section` |
| `step_sections` | ordered node type | The leaf sections that hold steps: `Scenarios` and `Edge Cases` for `test_section`, `Steps` for `data_flow` |
| `slots` | node type without content | The named sections the units it owns fill; api has `usage`, `options`, `output`, `exit_codes` |
| `units_file` | profile | `{type, file}` — which declared type is the unit type and the file its nodes live in; `{claim, claims.json}` by default. The composition of `project.json` and `module.json` skips that type |
| `similarity_threshold` | profile | The word-set Jaccard value at or above which `spex validate` lists a unit pair in its near-duplicate notes; 0.8 by default |

Version 3 also adds two field kinds the default profile uses — a reference whose
targets are every node type, the project and the modules (a unit's `owner`),
and a list of text (`retired`, on a term, a component and an api).

**Version ranges.** Two versions are checked, each against the range this
binary supports, each failing early with one message naming the file, the
version found and the range:

| Version | Declared in | Supported | Notes |
|---|---|---|---|
| `profile_version` | `profile.json` | 1 to 3 | version 1 and 2 documents resolve unchanged, with the version 2 conventions and version 3 declarations filled in |
| `spec_version` | `project.json` | 1 to 2 | absent means 1; a spec holding any `claims.json` must declare 2 |

New profile keys take a version so that an older reader fails with the range
message, not a decode error. A binary from before the `spec_version` check
does not check it, so forward protection starts with the release that
introduced the check: from it on, a binary refuses a newer spec with the range
message.
`spex migrate` moves a spec to the current `spec_version`, 2; from 1 it
stamps the version and rewrites nothing else.

## Units

Format v1 states every statement once, with an id, in the module whose
behaviour it is. A **unit** is any statement, rationale, code block, term or
exit code, and it has exactly one **owner**. A unit is a leaf of the merkle
tree like any node: it has its own hash, diff and journal entry, and a link
can name it.

A unit is `{id, name, owner, kind, text}`, in the `claims.json` beside the owner's
`module.json` (or beside `project.json`) as `{"units": [...]}`. Units never live in
`module.json` or `project.json`, so editing a unit's text does not move the
module's meta leaf.

| Field | Purpose |
|---|---|
| `name` | A random token — 12 lowercase hex characters, drawn once at creation, never derived from the text. Editing the text keeps the id; a unit is never renamed |
| `id` | The identity hash of `<module>/claim/<token>`, or `project/claim/<token>` for a project unit |
| `owner` | The identity hash of one node: a requirement, component, data flow, test section, api, a module, or the project (the identity hash of `project/<project name>`). Set at creation only |
| `kind` | `statement` (the default), `rationale`, `data`, `term` or `exit_code` |
| `text` | The statement; a term's definition; a data unit's verbatim block |

Per kind: `data` adds `lang`; `term` adds `label` (its name as prose writes it) and
`retired` (forms prose may not use); `exit_code` adds `label` and an integer `value`
and is owned by the project; a unit owned by an api adds `slot`, one of the api
type's slots. A rationale links the units it explains in a list after ` — `.

A node whose order matters — a component, data flow or test section, the types
the profile marks `ordered` — keeps its content leaf, and the leaf is that order.
Under the headings its type declares in `leaf_sections` the leaf holds one list
item a line, each either `- [[<id>]]` (a unit, the owner's own or one within
reach) or a step: `- <text>` holding at least one `[[<id>]]`, only in a section the
type's `step_sections` names. `###` and deeper headings group items inside a
section. A requirement, a module, the project and an api own unordered sets;
`spex render` writes the text.

Link only named nodes — terms, exit codes, components, apis, requirements,
modules — inside a sentence; a statement, rationale or data unit is listed, not
linked inline. A unit reaches a unit of another module only through that
module's place in `requires_module`; the project's units are in reach
everywhere. `spex validate`'s `format` check holds all of this, and only for a
module that has a `claims.json`: a module without one is left as it was.

## Identity hashes

Every node carries an `id`: 12 lowercase hex characters, the first 6 bytes of
`SHA256` over the node's identity string. The identity string is
`<type>/<name>` for project-scoped nodes and `<type>/<module>/<name>` for
module-scoped ones.

You do not invent these. Compute them:

```sh
spex hash-id --type requirement --name "Declared stack"
spex hash-id --type component --module merkle --name "Hasher"
```

`spex validate` recomputes every ID from its name and rejects any that does
not match (a unit's from its `<module>/claim/<token>`), so a hand-edited or stale hash fails the gate rather than silently
pointing somewhere wrong.

**Renaming a node changes its ID.** `spex node rename` performs it as one
transaction — new id, every reference and link repointed, the leaf moved — but
the pipeline still sees the old identity removed and a new one added. This is
intentional: the name is part of the node's identity, so changing it carries
task consequences.

## `project.json`

Required: `name`, `modules`.

| Field | Type | Purpose |
|---|---|---|
| `name` | string | Project name |
| `description` | string | Project description |
| `version` | string | Project version string |
| `requirements` | array | Project-level requirements |
| `modules` | array | Module declarations |
| `sections` | array | Project-level sections with typed envelopes |

### Requirements

Required: `id`, `type`, `name` — and `priority`, which the validator demands
even though the schema calls it optional.

| Field | Type | Purpose |
|---|---|---|
| `id` | identity hash | `SHA256("requirement/<name>")`, first 12 hex chars |
| `type` | `functional` \| `non_functional` | Requirement kind |
| `name` | string | Short name — what the ID derives from |
| `description` | string | The requirement itself, in full |
| `priority` | integer 0–4 | Required on a project requirement: the schema calls it optional, but `spex validate` rejects one without it (`project requirement <id> missing priority`) |
| `depends_on` | array of identity hashes | `depends_on` edges to other requirements |
| `derivation` | `"pending"` | Optional; declares a requirement not yet derived into any module — see below |

**Bootstrapping.** `validate` requires every project requirement to be derived
into at least one module requirement. A requirement written before its module
exists declares `"derivation": "pending"`: the coverage check then reports it
as a disclosure note instead of an error, and the gate stays green. Remove the
field once a module requirement carries its `preq_id`. Module requirements
have no such escape — the requirement-to-component link admits no exemption.

### Modules

Required: `id`, `name`, `path`.

| Field | Type | Purpose |
|---|---|---|
| `id` | identity hash | `SHA256("module/<name>")` |
| `name` | string | Module name |
| `path` | string | Relative path to the directory holding its `module.json` |
| `description` | string | Module description |
| `requires_module` | array of identity hashes | `requires_module` edges |

### Sections

Required: `id`, `name`, `type`. A section is a typed envelope with freeform
content preserved as raw JSON — renderers iterate sections generically and
reach the freeform fields without knowing the coupled module's schema. `type`
is the envelope discriminator (for example `coupled`).

## `module.json`

Required: `name`.

| Field | Type | Purpose |
|---|---|---|
| `name` | string | Module name — must match the declaration in `project.json` |
| `description` | string | Module description |
| `requirements` | array | Module-level requirements |
| `components` | array | Architecture components |
| `data_flows` | array | Data flows between components |
| `test_sections` | array | Integration and acceptance test descriptions |
| `apis` | array | External entry points this module provides |

### Module requirements

Required: `id`, `type`, `name`, `preq_id`.

Same shape as a project requirement, plus **`preq_id`** — the identity hash of
the project requirement this one derives from. That field is what keeps the
requirement tree connected: a module requirement never floats free. It must
not carry `priority` or `derivation`; the module schema rejects both.

### Components

Required: `id`, `name`, `content`.

| Field | Type | Purpose |
|---|---|---|
| `id` | identity hash | `SHA256("component/<module>/<name>")` |
| `name` | string | Component name |
| `description` | string | Short description |
| `content` | path | Relative path to its markdown leaf (`described_in` edge) |
| `implements` | array of identity hashes | Requirements this component implements |
| `uses` | array of identity hashes | Other components it depends on |

### Data flows

Required: `id`, `name`, `content`. Adds `uses` — the identity hashes of the
components involved in the flow.

### Test sections

Required: `id`, `name`, `content`. Adds `describes` — the identity hashes of
the components this section's tests cover.

### APIs

Required: `id`, `name`.

| Field | Type | Purpose |
|---|---|---|
| `id` | identity hash | `SHA256("api/<module>/<name>")` |
| `name` | string | The exact external surface string as callers write it — `spex diff`, `GET /v1/things` |
| `description` | string | What the entry point does |
| `provided_by` | array of identity hashes | Components in this module providing it |
| `group` | string | Freeform grouping label for renderers (`cli`, `http`, …). `spex` never branches on it |

An `api` node has no `content` field. It names a surface; the component that
provides it carries the prose.

## Content leaves

Any node with a `content` field points at a markdown file relative to the
module directory. That file is a leaf of the merkle tree, hashed by streaming
its bytes — so any byte change to it is a spec change.

Content files are ordinary markdown. Cross-references between spec nodes use
the `[[<identity-hash>|<display name>]]` form, which `spex validate` resolves;
an unresolvable link fails the gate.

## What validate enforces

Run `spex validate` before anything else. It checks:

- **Schema conformance** — every JSON file against its schema
- **Content resolution** — every `content` path exists on disk
- **ID derivation** — every `id` matches the hash of its own name
- **ID uniqueness** — within each array
- **DAG acyclicity** — no cycles across any edge type
- **Requirement coverage** — every requirement is implemented by a component
- **Test coverage** — every component is described by a test section
- **Link resolution** — every cross-reference resolves to a live node
- **Name consistency** — declared names agree across files
- **Coupled sections** — typed section envelopes are well formed
- **Format** — every module with a `claims.json`, and the project's units, hold
  format v1: owners, ordered leaves, link and text rules, reach. Near-duplicate
  unit pairs are reported as notes, never refusals. See [Units](#units)

Before any check runs, `spec_version` is held to its supported range (see
[Version ranges](#the-profile)). Each check lives in its own file under `validator/`, and each reports with the
path of the offending field.

One related check deliberately lives elsewhere: the *removed-name* check runs
in `spex diff`, not here, because it needs the classified changes to know
which name just disappeared. It reports as a completeness error and exits 2.
See [`commands.md`](commands.md).

## Generated files

`.spex/snapshot.json` is the merkle baseline: the tree as of the last ingest.
It moves only when `spex ingest` writes it, and moving it is a deliberate act
— see the drift and baseline discussion in [`skills.md`](skills.md).

`.spex/history.jsonl` is the task journal: append-only, one JSON object per
line, schema in `schema/journal-line.schema.json`. Fold it forward for the current
node-to-task mapping; read it whole for the biography of a node that has since
been removed. `spex map` queries it.
