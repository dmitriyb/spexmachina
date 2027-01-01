# Schema validation tests

## Setup

- [[63f9441d3992]]
- [[cae6b72503a5]]
- [[01afaefed61e]]
- [[7c9e738ad7fc]]
- [[7fbdb7bb86af]]

## Scenarios

- [[9576ac1c09e5]]

## Edge Cases

### S27: Declared and undeclared arrays and fields

- [[480816dad9a0]]
- [[c89060aae454]]
- [[2a93ef8812f1]]
- Declared array: validate the document above against the module schema composed from that profile, and read whether it passes validation. — [[b41e66eea94d]], [[656a3bb0cc7c]]
- Declared reference field: compose the schema from the same profile extended with a `serves` field on `endpoint`, of kind reference, target `component` and cardinality many, validate the same document with `"serves": ["000000000002"]` added to the endpoint entry, and read whether it passes validation. — [[1bf69c192049]]
- Declare `serves` with cardinality one instead, validate the document with the array form again, and look for an error on the type of `serves`. — [[1bf69c192049]]
- Declared text field with an enumeration: extend the profile with a `protocol` text field on `endpoint`, enum `["http", "grpc"]`, and validate two documents, the endpoint entry carrying `"protocol": "http"` in the first and `"protocol": "ftp"` in the second; read whether each passes validation, and look for the error of the second at `endpoints/0/protocol`. — [[1bf69c192049]]
- Declared integer field with bounds: extend the profile with a `port` integer field on `endpoint`, bounds 1–65535, and validate two documents, the endpoint entry carrying `"port": 8080` in the first and `"port": 0` in the second; read whether each passes validation, and look for the error of the second at `endpoints/0/port`, on the declared minimum. — [[1bf69c192049]]
- Declared required field absent: mark the profile's `protocol` field required, validate the endpoint entry without it, and look at `endpoints/0` for an error that names `protocol`; then validate the entry with `"protocol": ""`, and read whether it passes validation. — [[dff0d06c879f]]
- Undeclared field: validate the document carrying `"serves"` against the schema composed from the first step's profile, which declares no fields, and look for an error at the endpoint entry. — [[58b6eb71a04a]]
- Undeclared array: validate the first document with `"widgets": []` added, and look for an error at the root. — [[c4df44029dfb]]

### S28: The composed schema of a units file

- [[8971c5b54df1]]
- Run [[528f91e5fb7d]] over the fixture, which exits 0, then over three copies, each breaking one unit's shape: the rationale with `kind` `remark`; the term with `retired` given as a string instead of a list; the exit code with `value` given as a string. Over each broken copy, look for a schema conformance error, and compare the units file, the unit's index under `units` and the field that it names with the unit broken, the fields being `kind`, `retired` and `value`. — [[898ea049fa37]]
- Restore the field in each broken copy and run the command over it again: the copy validates. — [[898ea049fa37]]
- Take `lang` off the `data` unit and validate the units file against its composed schema. — [[f0e05a4d7849]]
- Put a `retired` list on a component in `module.json` and validate it, then put one on a data flow and validate again; read whether each passes validation, and look for an `additionalProperties` error at the data flow entry. — [[975f607f01b8]], [[58b6eb71a04a]]
