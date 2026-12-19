# Schema validation tests

## Setup

- [[3bf67e849b7e]]
- [[d520c7f885df]]
- [[ffa3748d0b3b]]
- [[31083d2f52aa]]

### Preconditions

- [[fb00b5a37de0]]
- [[5a2bec444034]]
- [[12d371911cc9]]
- [[8be5d7156fb2]]

## Scenarios

- [[9c16f81845e2]]

## Edge Cases

### S27: Declared arrays, declared fields and undeclared ones

- [[76c31e10f03a]]
- [[cb935b06e44b]]
- **Steps:** Validate documents against the composed schema: — [[78883b84c32d]], [[76c31e10f03a]]

#### Input (declared array)

- [[5f5d46d1afd4]]
- **Expected:** Passes, checking the declared array under the envelope and the identity-hash pattern. — [[76c31e10f03a]], [[0f0beab82ae7]], [[fabb6d516f26]]
- **Input (declared reference field):** compose instead from the same profile extended with a `serves` field on `endpoint` — kind reference, target `component`, cardinality many; the same document with `"serves": ["000000000002"]` added to the endpoint entry. — [[76c31e10f03a]], [[b308d9c9688a]]
- **Expected:** Passes (a declared reference field). Declared with cardinality one instead, the array form fails on type (cardinality one). — [[76c31e10f03a]], [[b308d9c9688a]]
- **Input (declared text field with an enumeration):** the profile extended with a `protocol` text field on `endpoint`, enum `["http", "grpc"]`; the endpoint entry carrying `"protocol": "http"` and, in a second document, `"protocol": "ftp"`. — [[76c31e10f03a]]
- **Expected:** The first passes; the second fails at `endpoints/0/protocol` (declared fields). — [[76c31e10f03a]]
- **Input (declared integer field with bounds):** the profile extended with a `port` integer field on `endpoint`, bounds 1–65535; the endpoint entry carrying `"port": 8080` and, in a second document, `"port": 0`. — [[76c31e10f03a]]
- **Expected:** The first passes; the second fails at `endpoints/0/port` on the minimum (declared fields). — [[76c31e10f03a]]
- **Input (declared required field absent):** the profile's `protocol` field marked required; the endpoint entry without it. — [[82882bedde1a]]
- **Expected:** Fails at `endpoints/0`, missing required `protocol`; `"protocol": ""` fails too (a required text field). — [[82882bedde1a]]
- **Input (undeclared field):** the `"serves"`-carrying document validated against the schema composed from the field-less profile of the first step. — [[cb935b06e44b]]
- **Expected:** Fails at the endpoint entry (undeclared field). — [[cb935b06e44b]]
- **Input (undeclared array):** the first document with `"widgets": []` added. — [[cb935b06e44b]]
- **Expected:** Fails at the root (undeclared array). — [[cb935b06e44b]]
- [[fcbde30124b4]]
- [[381eea512a43]]
- [[bb39d1ad8b8f]]

### S28: The units file's composed schema

- **When** [[528f91e5fb7d]] is run over it, then over three copies, each breaking one unit's shape: the rationale with `kind` `remark`; the term with `retired` given as a string instead of a list; the exit code with `value` given as a string. — [[a6cfe9af2884]], [[830c26208b27]]
- **Then** the first run exits 0. Each broken copy fails schema conformance, the error naming the units file, the unit's index under `units` and the field — `kind`, `retired`, `value` — and the same copy with the field restored validates. A `data` unit without `lang` passes the schema (fields not paired with kinds). A `retired` list on a component in `module.json` is accepted (a component's retired list), and on a data flow is rejected (undeclared field). — [[a6cfe9af2884]], [[a26e140f5751]], [[cb935b06e44b]]
