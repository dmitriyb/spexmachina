# Spec Reading Tests

## Setup

S9 states its fixture in its Given: a `spec/profile.json` declaring an `endpoint` type and a module carrying two endpoints with content files. Reading goes through `ReadSpec` over that spec directory with the profile resolved first, and the assertion is on the graph the reader returns.

## Scenarios

No module-level scenarios remain in this section; the case-level checks that were here live in Go `_test.go` files beside the component.

## Edge Cases

### S9: Declared arrays are read through the resolved profile

**Given** a `spec/profile.json` declaring an `endpoint` type (module-scoped, plural key `endpoints`, content-bearing), and a module.json carrying two endpoints with content files.

**When** `ReadSpec(specDir)` is called.

**Then:** The returned graph holds both endpoint nodes with their ids, names and loaded content, exactly as component nodes are held — SpecReader iterates the arrays the resolved profile declares rather than a fixed five, so a declared type's nodes reach every downstream renderer. Under the default profile the read set is exactly today's arrays.

### S10: Units are read and attached to their owners

**Given** a spec at `spec_version` 2 whose module carries a `claims.json` with a statement owned by a requirement, a term owned by the module and a statement owned by a component and listed in its leaf, and a project `claims.json` with one exit code.
**When** `spex render --format markdown` is run over it, and over a copy whose module `claims.json` is not valid JSON.
**Then** the first exits 0 and every unit's text appears beside its owner — the requirement's statement under its line, the term's text under the module's description, the component's statement in place of its leaf item; the second exits 1 with one message naming the units file and the module, and no output on stdout.

