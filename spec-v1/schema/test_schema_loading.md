# Schema loading tests

## Setup

- [[1d56877b192f]]
- [[70a31e395649]]
- [[c056e851ecf4]]
- [[d5b28002960a]]
- [[56dbc8de8118]]
- [[c87b077281a8]]
- [[ff804a915293]]
- [[a7d7da12ceb9]]
- [[a7b189369870]]
- [[9e5ab75fac4c]]
- [[7564776b13e3]]
- [[9971f8292d31]]
- [[3ca24710bec9]]
- [[e57c88250ac5]]
- [[96e7e19e90e1]]
- [[d05c145d9221]]
- [[1aa8e0e25ccd]]

### Build Preconditions

- [[8b36261bf852]]
- [[abd406909d25]]

## Scenarios

- [[f84e2325014c]]

### IdentityHash Scenarios

- [[189a4da11768]]

### [[cd726f8b088b]] Scenarios

#### P2: Default-profile composition against the shipped documents

- [[c4f0db132bd9]]
- [[c87b077281a8]]
- [[bb39d1ad8b8f]]
- **Steps:** Resolve the default profile, compose the project and module schemas from it, and compare each against its shipped static document as JSON values. — [[bb39d1ad8b8f]]
- **Expected:** The comparison finds no difference for either document. It does not exercise spec format version 1's rename. — [[d6c7fdb2982d]]

#### P4: A declared custom type with a reference field

- [[76c31e10f03a]]
- [[cb935b06e44b]]
- **Steps:** Resolve and compose the module schema. — [[76c31e10f03a]], [[78883b84c32d]]
- **Expected:** The composed module schema's `properties` holds an `endpoints` array with the envelope constraints, and its entry definition carries one property per declared field — enum-constrained for the text field, an array of identity hashes for the reference field; a document with an array the profile does not declare, or a field the type does not, is rejected. — [[76c31e10f03a]], [[fabb6d516f26]], [[cb935b06e44b]]

#### P5: Resolving one profile twice

- **Steps:** Resolve the same profile (default and file-backed) twice. — [[27548cc05a37]]
- **Expected:** The two runs give byte-identical resolved profiles and byte-identical composed schemas. — [[27548cc05a37]]

#### P6: A new reference field on a built-in type

- [[381eea512a43]]
- [[c35eb3969c39]]
- **Steps:** Resolve the profile and compose the module schema. — [[381eea512a43]], [[c35eb3969c39]]
- **Expected:** Resolution succeeds and the composed component definition carries an `audits` array-of-identity-hash property beside the built-in fields. — [[fabb6d516f26]]

#### P7: A version 2 profile and a version 1 profile

- [[15d728853c9c]]
- [[29ac5230bf6f]]
- [[e961c022d443]]
- [[a3c991f25750]]
- **When** `spex validate` and then `spex profile show` are run over each. — [[15d728853c9c]], [[29ac5230bf6f]], [[e961c022d443]], [[a3c991f25750]]
- **Then** both validate runs exit 0. Over the first, `spex profile show` prints `ep_` and the two headings, in that order, on `endpoint`, and `arch_`, `flow_`, `test_` with the default headings on the built-in content-bearing types. Over the second it prints the same built-in conventions, and the document it prints, written back as `spec/profile.json`, resolves to an equal document on the next run. — [[e961c022d443]]

#### P8: A version 4 profile, and a profile with undeclared keys

- [[e7855b0d9d96]]
- [[e3f180ffe2eb]]
- [[2454ade2da8d]]
- **When** `spex validate`, `spex diff`, `spex profile show` and `spex node add` are run over each. — [[e7855b0d9d96]], [[e3f180ffe2eb]], [[2454ade2da8d]]
- **Then** over the first, every command exits 1 with one message on stderr naming the file, version 4 and the supported range 1 to 3, and no other output. Over the second, every command exits 1 with one message naming the file and the defective declaration — the key on a type that carries no content leaf, or the undeclared key — and no conformance error follows it. — [[2454ade2da8d]], [[e3f180ffe2eb]], [[090628338297]], [[e7855b0d9d96]]

#### P9: Five valid profiles across versions

- [[ec3d3a4715a9]]
- **When** `spex validate` and then `spex profile show` are run over each. — [[ec3d3a4715a9]], [[3656653c42d1]]
- **Then** every validate run exits 0. Over the first two, `spex profile show` prints the claim type at both scopes, the `ordered`, `step_sections` and `slots` declarations, `claims.json` and the default threshold, and over the second it prints the same document as over the first. Over the third it prints the declared file name, the declared threshold and exactly the declared marks. Over the fourth it prints no units file and the threshold the default profile document declares. Over the fifth it prints the declared `claim` type as declared, an ordinary type with no units file naming it. — [[3656653c42d1]], [[29ac5230bf6f]], [[ec3d3a4715a9]]

#### P10: Five misplaced declarations

- **When** `spex validate` and `spex profile show` are run over each. — [[e7855b0d9d96]]
- **Then** each exits 1 with one message on stderr naming `spec/profile.json` and the defective declaration — for the first, the key and the version 3 that introduced it — and no conformance error follows. — [[2454ade2da8d]], [[e7855b0d9d96]]

#### V1: Three spec_version declarations

- [[1cbfb5001c0b]]
- [[d8dbe073605c]]
- **When** `spex validate` and `spex render --format json` are run over each. — [[1cbfb5001c0b]], [[d8dbe073605c]]
- **Then** over the first, both exit 1 with one message on stderr naming `project.json`, version 3 and the supported range 1 to 2, and no other output; over the second, both refuse with one message naming `project.json` and the version 2 a units file requires, before any conformance check; over the third, `spex validate` exits 0. — [[1cbfb5001c0b]], [[d8dbe073605c]]

### [[65013bcc73e6]] Scenarios

#### J1: An undeclared event on the third line of `.spex/history.jsonl`

- **When** `spex map list` and then `spex plan` are executed over it. — [[65013bcc73e6]]
- **Then** each exits with the not-a-spex-project code before reading the store, stderr naming `spex doctor` (for `spex map list`, the offending line as well), and no output document is produced. The same line as valid JSON with a declared `event` is accepted by both. — [[65013bcc73e6]]

### [[b9ef2bb77f63]] Scenarios

#### T1: Three `--tasks` files that violate the schema

- [[41f5c6efbd7a]]
- [[ac29b1bd0669]]
- [[71b6e03dcd87]]
- [[8a7d66e7d960]]
- **When** `spex plan --diff <diff> --tasks <file>` is executed. — [[41f5c6efbd7a]]
- **Then** exit code is 1 and stderr names the input that failed — the `--tasks` file; no changeset is written. The same file with `version: 1` and only `open` / `in_progress` statuses is accepted. — [[ac29b1bd0669]]

## Edge Cases

### E3: Two builds of the same source

- [[27548cc05a37]]
- Build the binary, call `ProjectSchema()`, store the SHA-256 hash. — [[27548cc05a37]]
- Build again (same source), call `ProjectSchema()`, compute hash. — [[27548cc05a37]]
- **Expected:** Hashes are identical. — [[27548cc05a37]]
