# SchemaChecker

Checks `project.json`, every `module.json` and every units file beside them against the effective JSON Schemas — the documents the schema module composes from the resolved profile — which is the whole of [[8599f07272ad|JSON schema conformance]].

## Responsibilities

- Obtain the composed project, module and units-file schemas from the schema module by the resolve-then-compose path: resolve the spec directory's profile through the schema module's resolution and hand the result to its composition entry points. The zero-argument schema reads compose from the built-in default profile only, so they are not this checker's path — a spec directory supplies only the optional profile the composition reads; under the default profile the composed project and module documents equal the previously shipped static ones; the units-file schema has no shipped predecessor
- Parse and validate `spec/project.json` against the composed project schema
- Parse and validate each `spec/<module>/module.json` against the composed module schema
- Parse and validate each units file — the file the resolved profile's units file declaration names, beside `project.json` and beside each `module.json` — against the composed units schema. A units file is the one place a unit's fields are held, and the format check's `fields` rule presumes this conformance; a profile declaring no units file composes no units schema, and none is read
- Collect all schema violations as structured errors

A malformed profile never reaches this checker as a conformance error: composition happens before any check runs, so a broken profile is a single early failure naming the profile file, and no half-composed schema is ever validated against.

## Interface

Given the path to a spec directory, the checker returns a flat list of validation entries — empty when every file conforms. It reads `project.json` first and takes the set of modules to check from that file's `modules` array, so a `project.json` that cannot be read or cannot be parsed as JSON yields that single entry and no module.json or units file is opened. A `project.json` that parses but violates the schema is different: its violations are reported and the modules it declares are still checked. The checker never mutates the spec and never writes output — aggregation, sorting and formatting belong to ErrorReporter.

The spec directory is an input rather than a fixed location, and no path inside it is treated specially, so spex-machina's own spec directory is checked by the same call as any other. That is the whole of [[b95862937dd0|self-validation]]: there is no separate mode to enter.

## Behavior

1. Read `project.json` from the spec directory
2. Validate it against the project schema
3. For each module declared in `project.json`, read `<module.path>/module.json`
4. Validate each against the module schema
5. Beside `project.json` and each `module.json`, read the units file when one exists and validate it against the units schema; its absence is not an error
6. Return all violations — do not stop at the first error

The composed schemas are compiled once per process and then reused, and each file is validated in a single pass, so a spec of a hundred modules costs one compilation and one validation call per file — well inside the budget [[b42c5cdf874b|fast validation]] sets.

## Error Format

Each error includes:
- `path`: the file's display path — `project.json`, `<module-path>/module.json`, or the units file's path beside either — followed by a JSON pointer to the violating field when the violation locates one (e.g., `project.json:/modules/0/name`, `alpha/claims.json:/units/0/kind`)
- `message`: Human-readable description of the violation
- `schema_path`: JSON Schema path that was violated. The path points into the composed document, not a committed file, so the resolved profile is part of what a reader needs to interpret it — under the default profile it reads exactly as it always has
