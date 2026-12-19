# Conformance and content tests

## Setup

- [[9ff8c0b81723]]
- [[0c5a39b25f61]]
- [[7751e55c3b4b]]
- [[029c28bac3d7]]
- [[72f85b288ba9]]
- [[96b24b356698]]

### Shared Assertions

- [[fa31618e418d]]
- [[c70410fa89f2]]
- [[4c1348975b03]]
- [[bcbb1dc85161]]
- [[66646c2a0ec5]]
- [[0c2380538366]]
- [[05c1b150e1f9]]
- [[ee2f7181d46d]]
- [[44e2200c671c]]

## Scenarios

### S15: checks module schema conformance and missing content files

- [[3c841328b785]]
- [[56c8f948feca]]
- **When** `CheckSchema` and `CheckContentPaths` are both called. — [[3c841328b785]], [[56c8f948feca]]
- **Then** `CheckSchema` returns one error referencing `beta/module.json`. `CheckContentPaths` returns one error referencing the missing file in `beta/`. No errors reference `alpha` (no entries when content resolves). — [[56c8f948feca]], [[60d68e8a620a]]

### S16: checks schemas composed from the resolved profile and schema_path and the profile

- [[eab68b3395d6]]
- [[a36547e72d9a]]
- **When** `CheckSchema(specDir)` is called over the fixture and over the copy. — [[eab68b3395d6]], [[a36547e72d9a]]
- **Then** zero errors over the fixture, and one `additionalProperties` error at `alpha/module.json` over the copy. The error's `schema_path` is read against the schema composed from the profile that run resolved. — [[a36547e72d9a]]

### S17: checks a malformed profile

- **When** the validation pipeline runs. — [[4c1348975b03]]
- **Then** one error naming `spec/profile.json` and the parse defect, and zero schema-conformance errors. — [[4c1348975b03]]

### S18: checks the declared content-bearing types

- [[05adfb2a24f3]]
- **When** `CheckContentPaths(specDir)` is called. — [[05adfb2a24f3]]
- **Then** one `content` error for the endpoint's declared path. — [[05adfb2a24f3]], [[56c8f948feca]]

### S19: checks units files against their schema

- [[d0fb649f7081]]
- **When** `spex validate` is run over the fixture, over each broken copy, and over each copy with the field restored. — [[d0fb649f7081]], [[a26393fc7da6]], [[e68cf7c908cf]]
- **Then** the fixture and every restored copy exit 0 (a valid spec exits 0). Each broken copy exits 1 with exactly one `check: "schema"` entry, its `path` the units file followed by the JSON pointer to the unit's index and the field — `alpha/claims.json:/units/<index>/kind`, `alpha/claims.json:/units/<index>/retired`, `claims.json:/units/0/value` (the pointer to the violating field). No entry names `beta` (no units file is no error). The three copies are S28's breakages in [[96f944302b78]], so these runs assert that scenario's [[528f91e5fb7d]] half. — [[a26393fc7da6]], [[44e2200c671c]], [[e68cf7c908cf]]
