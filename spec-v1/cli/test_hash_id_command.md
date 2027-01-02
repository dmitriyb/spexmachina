# Hash ID Command Tests

## Setup

- [[ab6bc37d6e9c]]
- [[3f82129e54fb]]

## Scenarios

- For the hash of a component, run `spex hash-id --module plan --type component --name NodeMatcher`, compare stdout for equality with `schema.IdentityHash("plan", "component", "NodeMatcher")`, and read the exit code. — [[f97f21cdafc2]], [[ebfa84d484e2]]
- For the hash of a module, run `spex hash-id --type module --name schema`, compare stdout for equality with `schema.IdentityHash("module", "schema")`, and read the exit code. — [[f97f21cdafc2]], [[ef0e170ac7a0]], [[ebfa84d484e2]]
- For the hash of a project-level requirement, run `spex hash-id --type requirement --name "Validate spec structure"`, compare stdout for equality with `schema.IdentityHash("project", "requirement", "Validate spec structure")`, and read the exit code. — [[f97f21cdafc2]], [[bab57cbbb364]], [[ebfa84d484e2]]
- For the hash of a module-level requirement, run `spex hash-id --module validator --type requirement --name "ID uniqueness"`, compare stdout for equality with `schema.IdentityHash("validator", "requirement", "ID uniqueness")`, and read the exit code. — [[f97f21cdafc2]], [[bab57cbbb364]], [[ebfa84d484e2]]
- For each of the types `milestone` and `scenario`, neither of which the default profile's type list carries, run `spex hash-id --type <type> --name x`, and read the exit code and the error. — [[ce551cbda3d7]], [[7d859529d8af]]
- For all module-scoped types, run `spex hash-id --module alpha --type <type> --name Foo` for each type in `[component, data_flow, test_section, api]`, and compare stdout for equality with `schema.IdentityHash("alpha", "<type>", "Foo")`. — [[f97f21cdafc2]]
- For the form of the output, run 8 different invocations of [[6c378662424f]] with varying inputs, and match every output line against `^[a-f0-9]{12}$`. — [[dff56cf24d87]]
- For determinism, run `spex hash-id --module plan --type component --name NodeMatcher` twice with the compiled `spex` binary, and compare the two outputs. — [[399fdf68699d]]

## Edge Cases

- With the `--type` flag missing, run `spex hash-id --name Foo`, and read the exit code and stderr. — [[98c776306052]]
- With the `--name` flag missing, run `spex hash-id --type component`, and read the exit code and stderr. — [[98c776306052]]
- With a module-scoped type and no `--module`, run `spex hash-id --type component --name Foo`, and read the exit code and stderr. — [[2727d5b3d3c0]]
- With an unknown `--type` value, run `spex hash-id --type bogus --name Foo`, read the exit code, and compare stderr with the set of valid types built from the resolved profile rather than with a literal. — [[ce551cbda3d7]], [[033b4f618598]]
- For a type declared by the profile, place a `spec/profile.json` that declares an `endpoint` type under the spec directory, run `spex hash-id --module alpha --type endpoint --name Foo`, compare stdout for equality with `schema.IdentityHash("alpha", "endpoint", "Foo")`, and read the exit code. — [[033b4f618598]], [[f97f21cdafc2]], [[ebfa84d484e2]]
- Run the same invocation, `spex hash-id --module alpha --type endpoint --name Foo`, without the profile file, where `endpoint` is an unknown type, and read the exit code and the error. — [[ce551cbda3d7]], [[7d859529d8af]]
- With a `--module` flag supplied for a module node, run `spex hash-id --module ignored --type module --name schema`, compare stdout for equality with `schema.IdentityHash("module", "schema")`, and read the exit code. — [[ef0e170ac7a0]], [[f97f21cdafc2]], [[ebfa84d484e2]]
