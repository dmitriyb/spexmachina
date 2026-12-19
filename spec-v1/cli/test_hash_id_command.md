# Hash ID Command Tests

## Setup

- [[5b4a2a1104c9]]
- [[47c52111274b]]
- [[506b0394f0a2]]

## Scenarios

### S1: Module-scoped component

- [[de7021b05772]]
- Run `spex hash-id --module plan --type component --name NodeMatcher`. — [[de7021b05772]], [[a4db61849484]], [[304abd3174a4]], [[b6741f556b54]]
- Assert stdout equals `schema.IdentityHash("plan", "component", "NodeMatcher")` (hash, type mapping) and exit code is 0 (exit 0). — [[de7021b05772]], [[a4db61849484]], [[304abd3174a4]], [[b6741f556b54]]

### S2: Module node

- [[d3b67cc161a4]]
- Run `spex hash-id --type module --name schema`. — [[d3b67cc161a4]], [[b6741f556b54]]
- Assert stdout equals `schema.IdentityHash("module", "schema")` and exit code is 0 (exit 0). — [[b6741f556b54]]

### S3: Project-level requirement

- [[c79f478a0a59]]
- Run `spex hash-id --type requirement --name "Validate spec structure"`. — [[c79f478a0a59]]
- Assert stdout equals `schema.IdentityHash("project", "requirement", "Validate spec structure")` and exit code is 0 (exit 0). — [[a4db61849484]], [[b6741f556b54]]

### S4: Module-level requirement

- Run `spex hash-id --module validator --type requirement --name "ID uniqueness"`. — [[de7021b05772]]
- Assert stdout equals `schema.IdentityHash("validator", "requirement", "ID uniqueness")` and exit code is 0 (exit 0). — [[b6741f556b54]]

### S5: Unknown type

- [[4b34b4dbd37a]]
- For each type in `[milestone, scenario]`, absent from the default profile's types: — [[bbcb0b700c89]]
- Run `spex hash-id --type <type> --name x`. — [[bbcb0b700c89]], [[4b34b4dbd37a]], [[46cbd1beeeef]]
- Assert exit code is non-zero and the error mentions an unknown type. — [[46cbd1beeeef]], [[4b34b4dbd37a]]

### S7: Module-scoped types

- For each type in `[component, data_flow, test_section, api]`: Run `spex hash-id --module alpha --type <type> --name Foo`. — [[eb33041978be]], [[86cbba281da5]], [[a72534337243]], [[677650bf133d]]
- Assert stdout equals `schema.IdentityHash("alpha", "<type>", "Foo")` (type mapping). — [[304abd3174a4]]

### S8: Hex form

- [[1de9fa13e827]]
- Run 8 different invocations with varying inputs. Assert every output line matches `^[a-f0-9]{12}$`, with no trailing newline junk. — [[1de9fa13e827]]

### S9: Pure function

- [[3c4b6e443ac6]]
- Run `spex hash-id --module plan --type component --name NodeMatcher` twice. Assert both outputs are identical. — [[3c4b6e443ac6]]

### Error Scenarios

#### E1: Missing `--type`

- [[9625de69a0ee]]
- Run `spex hash-id --name Foo`. — [[9625de69a0ee]]
- Assert exit code is 1 and stderr contains a usage error mentioning `--type`. — [[9625de69a0ee]], [[72be3ad404c8]]

#### E2: Missing `--name`

- [[0014d36ab602]]
- Run `spex hash-id --type component`. — [[0014d36ab602]]
- Assert exit code is 1 and stderr contains a usage error mentioning `--name`. — [[0014d36ab602]], [[72be3ad404c8]]

#### E3: Missing `--module`

- [[0df9946982f2]]
- Run `spex hash-id --type component --name Foo`. — [[0df9946982f2]], [[eb33041978be]]
- Assert exit code is 1 and stderr contains `--module is required for type "component"`. — [[0df9946982f2]], [[eb33041978be]]

#### E4: Unknown type

- Run `spex hash-id --type bogus --name Foo`. — [[c00c2197f1dc]], [[4b34b4dbd37a]]
- Assert exit code is 1 and stderr lists the valid types, compared against the resolved profile's declaration plus `module` (valid set, default list) rather than a literal. — [[4b34b4dbd37a]], [[c00c2197f1dc]], [[bbcb0b700c89]]

#### E4b: Profile-declared type

- Run `spex hash-id --module alpha --type endpoint --name Foo`. — [[de7021b05772]], [[c00c2197f1dc]]
- Assert stdout equals `schema.IdentityHash("alpha", "endpoint", "Foo")` and exit code is 0 (profile-declared types). Run the same invocation without the profile file and assert exit code 1 (unknown type). — [[de7021b05772]], [[c00c2197f1dc]], [[4b34b4dbd37a]]

#### E5: `--module` ignored for a module node

- [[9a95bf502c4e]]
- Run `spex hash-id --module ignored --type module --name schema`. — [[9a95bf502c4e]]
- Assert stdout equals `schema.IdentityHash("module", "schema")` and exit code is 0 (exit 0). — [[b6741f556b54]]
