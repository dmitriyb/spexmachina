# JournalLineSchema

The journal-line JSON Schema definition, shipped as `schema/journal-line.schema.json`. It validates each line of the task journal — the
append-only log linking spec nodes to tasks, living in the `.spex/` state directory the lifecycle
pre-flight resolves; the line format is the contract and is indifferent to the file's location —
and those line shapes are the whole of
[[43e38a51a7e0|what the journal may hold]]: change events, the registered event, receipt
events, and nothing else.

## Scope

Defines the JSON Schema for one journal line, covering:

- **Change events**: `event` drawn from `added` / `removed` / `modified`, plus `eid`, `node`,
  `name`, `node_type`, `module`, `before`, `after`, `git_head`, `proposal`, and an optional
  `path` — the node's content-leaf path, present when the node has one. `before` and `after`
  admit `null` — an add has no before, a removal no after.
- **Registered event**: `event: "registered"`, plus `eid` (of the form `<git_head>:<slug>`),
  `proposal` (the slug), and `git_head`. No `node` field — registration opens a proposal's
  lifecycle before any spec change exists, and the epic's `task_created` references this event.
- **Task receipts**: `event` drawn from `task_created` / `task_closed` / `task_retargeted`, plus
  `task_id` and a `for` (an `eid`). `task_retargeted` records a task whose target moved to a new
  state without lifecycle: its `for` references the retarget's own `modified` event, and the fold
  treats it as task-bearing exactly as it treats `task_created`. A `task_created` carrying a
  `proposal` slug instead of `for` remains admitted as a legacy shape: pre-migration epic lines
  validate as inert history, but no new append uses it.
- **Refresh receipts**: `event: "refresh"`, `git_head` (admitting recorded absence), `absorbed`
  (an array of `eid`s). One shape serves both producers: whole-run refresh batches and the
  per-node absorptions a normal run's changeset carries in its `absorbed` array close their
  `modified` events with the same receipt.
- **Format constraints**: `node` is constrained to the 12-character identity-hash pattern; a
  *legacy* epic receipt's `proposal` carries the slug-shaped reference instead — current epic
  receipts reference the registered event through `for` like every other receipt. `node_type` names the kind of node a change event describes, as a
  type-name-shaped string (`^[a-z][a-z0-9_]*$`), not a compiled-in enumeration: which names are
  admissible is the resolved profile's declaration, checked at the write boundary by ingest's
  JournalEncoder, so the format is the same for every project while the admissible kinds follow
  the profile — and each line is a self-contained object: there is no envelope, no counter, and no
  integer id anywhere in the format. Every line shape also admits an optional integer `v` — the
  journal-line [[b1baa51bd7a9|format version]], metadata outside any hashed payload: absent
  means version 1, so no existing line changes meaning; a writer stamps the current version, 1;
  and the schema pins no upper bound, because the journal is append-only and permanent, so
  readers accept every version from 1 forward, forever. The journal-line version moves on its own
  clock: the profile format's moves to versions 2 and 3 and the spec format's move to version 2
  stamp no different `v` and change no line.

## Design Notes

### Single key format across the pipeline

A change event's `node` is that node's identity hash. The merkle tree keys its leaves by the same
identity hash, so plan's node matching joins a changed merkle node against the journal fold with no
key translation anywhere. Tracker labels carry the *event* id instead (`spex:<eid>`) — an
adapter-facing idempotency key spex reads nothing from, so no label ever needs parsing back into a
node key. Earlier formats used `<module>/<node_type>/<integer_id>` keys
that required rekeying between merkle and the retired record file; that translation layer died when
identity hashes were introduced, and the journal keeps the single-format property.

### `node_type` names a declared kind, and the schema does not enumerate them

The schema fixes the field's shape; the resolved profile fixes its membership. What a change event
may describe is a node type the profile declares: the task-owning kinds — the plan-relevant list,
`data_flow`, `component` and `test_section` under the default — and `requirement`, `api` and, from
profile format version 3, `claim`, the unit type; under
the default profile every one of them is also refresh-absorbable in both directions. A proposal is never a change event's subject; it
appears as the slug on the `registered` event that opens its lifecycle. A `meta` leaf is never a
declared type, so no change event carries it. Task receipts pair with events of task-owning kinds
and, for epics, with the registered event; requirement, api and claim events exist so refresh
absorption is on the record, never to mint tasks — a unit's added or removed event is absorbable,
and a unit's edit reaches a task only through the plan-relevant leaves it moves. A kind of spec content that exists only as part of a
component's contract is not a declared type and has no event, because it never owns a task of its
own — it reaches the tracker inside the task of the component it belongs to.

The schema once enumerated those five names itself. It stopped for two reasons. A profile may
declare a further task-owning kind — an `endpoint`, say — and the receipt of that kind's task has
to reach the journal, or the profile is not usable end to end. And the journal is append-only and
permanent while a profile is not: a line written under a profile that later drops a type must
still validate on every read, which a schema composed from the current profile could not promise.
So the format stays profile-independent, and the boundary still fails closed — one step later:
ingest validates every line against this schema and then checks each change event's `node_type`
against the resolved profile's declared types before the append commits, so a batch that somehow
constructed an event for an undeclared kind is rejected at the write boundary, leaving the journal
untouched. The corollary is that retiring a kind of spec content that never owned an event is not
a journal migration: no line named one, so no line has to be rewritten.

### The journal records what the pipeline did, never completion

`task_closed` is a receipt for a close op the pipeline issued — a removed node's live task
cancelled, or a folded-back test section's — and nothing else. A task its implementer finished
leaves no line: the pipeline did not close it, so the journal does not say it closed. A node
whose work spans several generations therefore carries several `task_created` lines with no
`task_closed` between them, and the schema admits that sequence without comment, because it
validates one line at a time and knows no lifecycle. Whether a task is still live is a question
for the task-state artifact plan reads at run time, not for this format; the journal's answer is
which task a node's latest change is paired with, and the fold gives it.

### Per-line validation, not per-file

Each line validates independently. That is what lets the map query surface name the exact line
that violates the schema, and what lets a gating reader treat one bad line as degradation rather
than a poisoned file — semantics the retired whole-file envelope could not express.

### No cross-line constraints in schema

The schema does not enforce that a receipt's `for` references an existing `eid`, that event ids
are unique, or that a node's events are ordered sensibly. JSON Schema cannot express cross-line
constraints over a JSONL stream. These are enforced programmatically by ingest's invariants at
append time and surfaced by the fold at read time.

### A sibling contract for the other direction

This schema governs what spex remembers; its sibling `task-state.schema.json` governs what spex
is told. The two are deliberately disjoint in what they can say: the journal never carries a
status, and the task-state document never carries history. Plan joins them on the one field both
have — `task_id`, the tracker's own id as the receipt recorded it — and nothing else crosses.
