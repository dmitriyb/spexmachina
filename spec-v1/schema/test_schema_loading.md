# Schema loading tests

## Setup

- [[0fd494841b8f]]
- [[4efc99dcb2d5]]
- [[0ef49e6a750b]]

### Build preconditions

- [[943da851fe50]]
- [[62dfa8d996fa]]
- [[7335f793413e]]

### Profile scenarios

- [[27cc28d3bc63]]

## Scenarios

### P2: Composed schemas and the shipped static documents

- Resolve the built-in default profile, compose the project and module schemas from it, and compare each against its shipped static schema document, which stands as the golden record. — [[fe98d5a1ca77]], [[0cf4589a9962]]

### P4: A declared custom type

- Place a valid `spec/profile.json` declaring a module-scoped `endpoint` type with plural key `endpoints`, a required content leaf, a text field carrying an enumeration and a reference field targeting `component`. — [[d632620c2f33]], [[2179aee9471a]]
- Resolve the profile, compose the module schema, and read the `endpoints` array in its `properties`, and on the entry definition of that array the envelope, the enumeration of the text field and the array items of the reference field. — [[b41e66eea94d]], [[656a3bb0cc7c]], [[1bf69c192049]]
- Validate against the composed schema a document with an array the profile does not declare, and one with a field the type does not declare. — [[c4df44029dfb]], [[58b6eb71a04a]]

### P5: One profile resolved twice

- [[780af581e259]]
- Take one profile in both forms, the built-in default and a file-backed `spec/profile.json`, resolve each form twice, and compare the bytes of the resolved profiles and of the composed schemas across the runs. — [[780af581e259]]

### P6: A new reference field on a built-in type

- Place a `spec/profile.json` declaring the default ontology plus an `audits` reference field, one the built-in shape never carried, on the built-in `component` type, targeting `component`; then resolve the profile and compose the module schema. — [[94d59d852845]]
- Read the outcome of the resolution, and on the composed component definition the array items of `audits` and the built-in fields beside it. — [[94d59d852845]], [[1bf69c192049]]

### P7: Conventions of a version 2 and a version 1 profile

- Set up two fixture specs, each valid: the first with a `spec/profile.json` at `profile_version` 2 declaring the default types plus `content_prefix` `ep_` and `leaf_sections` `Contract`, `Errors` on a module-scoped content-bearing `endpoint` type; the second with a `spec/profile.json` at `profile_version` 1 declaring the default types and neither `content_prefix` nor `leaf_sections`. — [[4e4e1f6705ca]], [[895578b07dff]]
- Run [[528f91e5fb7d]] and then [[574e8085f3c9]] over each; both runs of [[528f91e5fb7d]] exit 0. — [[4e4e1f6705ca]]
- Read what [[574e8085f3c9]] prints over the first: the version 2 profile's conventions resolve, so `endpoint` carries `ep_` and the two headings `Contract` and `Errors`, in that order; then compare the prefixes and headings of the built-in content-bearing types with the default ones. — [[4e4e1f6705ca]], [[edd599857519]], [[042785352ea4]]
- Read what [[574e8085f3c9]] prints over the second, and compare the prefixes and headings of the built-in content-bearing types with those printed over the first. — [[4e4e1f6705ca]]
- Write the document printed over the second back as `spec/profile.json`, resolve it on the next run, and compare the two documents for equality. — [[4e4e1f6705ca]]

### P8: A version 4 profile and a profile with misplaced and unknown keys

- [[68d5dbaa7e05]]
- [[3efdf0fbaa9b]]
- Set up two fixture specs, each otherwise valid: the first whose `spec/profile.json` declares `profile_version` 4; the second whose profile is at version 2 and carries a `leaf_sections` on the built-in `api` type and a top-level key the format does not declare. — [[9c1861a019f0]], [[d64131f0d0a2]], [[9f59ee8a60a2]], [[e5760cde5257]]
- Run [[528f91e5fb7d]], [[d487fc9c4fa5]], [[574e8085f3c9]] and [[e4ce2bde9c43]] over each, and read the exit status, stdout and stderr of every run. — [[68d5dbaa7e05]], [[3efdf0fbaa9b]], [[8aa19bfd1cd7]]
- Over the second, look in the message of each command for the file and for either of the two keys, the `leaf_sections` of `api` or the undeclared one. — [[68d5dbaa7e05]], [[d64131f0d0a2]], [[9f59ee8a60a2]]

### P9: Unit declarations across profile versions

- Set up five fixture specs, each valid and holding no units file: the first with no `spec/profile.json`; the second whose `spec/profile.json` is the default profile written at `profile_version` 2; the third whose `spec/profile.json` is at `profile_version` 3 and declares the default types with `ordered` on `component`, `step_sections` `Steps` on `data_flow`, `slots` `usage` and `output` on `api`, the units file name `units.json` and a similarity threshold of 0.6; the fourth at `profile_version` 3 declaring the default types and neither `units_file` nor `similarity_threshold`; the fifth at `profile_version` 2 declaring a type of its own named `claim`. — [[43e303b08cf2]], [[ef0d7d4dd494]], [[2d073721c1fd]]
- Run [[528f91e5fb7d]] and then [[574e8085f3c9]] over each; every run of [[528f91e5fb7d]] exits 0. — [[43e303b08cf2]]
- In what [[574e8085f3c9]] prints over the first two, read the `claim` type and its scopes, the `ordered`, `step_sections` and `slots` declarations, the units file name and the threshold, and compare the document printed over the second with the one over the first for equality. — [[ef0d7d4dd494]], [[c44fa960855d]], [[22bfdcbd85fa]], [[f8175e470b82]]
- Over the third, compare the printed file name and threshold with the declared ones; the printed marks are exactly the declared ones. — [[3b59a45a18d8]]
- Over the fourth, look in the printed document for a units file, and compare the printed threshold with the one in the default profile document. — [[2d073721c1fd]]
- Over the fifth, compare the printed `claim` type with the declared one, and look for a units file that names it. — [[ef0d7d4dd494]]

### P10: A version 3 key in an earlier version and misplaced unit declarations

- [[3646d27527da]]
- Set up five fixture specs, each otherwise valid: the first at `profile_version` 2 whose `component` carries `ordered`; the second at version 3 whose `api` carries `ordered`; the third at version 3 whose `data_flow` names a step section absent from its `leaf_sections`; the fourth at version 3 whose `component` carries `slots`; the fifth at version 3 whose `units_file` names the file `sub/claims.json`. — [[3646d27527da]], [[d64131f0d0a2]], [[ff296a648451]], [[a2fed9f9052e]], [[0ad785e06ccc]]
- Run [[528f91e5fb7d]] and [[574e8085f3c9]] over each, read the exit status, and look in stderr for the number of messages, the file and the declaration named, and any conformance error; over the first, the message names with the key the version 3 that introduced it. — [[68d5dbaa7e05]], [[8aa19bfd1cd7]], [[3646d27527da]]

### V1: Three declarations of the spec format version

- [[b217bd074701]]
- [[e1c81bb9e222]]
- Set up three fixture specs, each otherwise valid: the first whose `project.json` declares `spec_version` 3; the second declaring `spec_version` 1 with a `claims.json` beside one module's `module.json`; the third the same spec as the second, declaring `spec_version` 2. — [[b217bd074701]], [[e1c81bb9e222]]
- Run [[528f91e5fb7d]] and [[2c08890a5e56]] with `--format json` over each, and read the exit status, stdout and stderr; over the third, [[528f91e5fb7d]] exits 0. — [[b217bd074701]], [[e1c81bb9e222]]

### J1: A line that fails the schema

- [[794ba17dd69a]]
- Set up an initialised project whose `.spex/history.jsonl` carries, as its third line, a well-formed JSON object that violates [[65013bcc73e6]]: its `event` is outside the declared set. — [[794ba17dd69a]], [[0717994ad0dc]]
- Run [[394ec2c8d669]] and then [[ca0f477fdded]] over it, read the exit status, stdout and stderr of each, and look in the stderr of [[394ec2c8d669]] for the offending line as well. — [[794ba17dd69a]]
- Give the same line, as valid JSON, a declared `event` and run both commands again: both accept it. — [[0717994ad0dc]]

### T1: A task-state document that fails the schema

- [[95f64ad8c7b6]]
- Write a `--tasks` file that is valid JSON but violates [[b9ef2bb77f63]] in one of three ways: an entry with `status: "closed"`, an envelope with `version: 2`, or the tracker's raw listing shape instead of `{version, tasks}`. — [[577c9d9d942a]], [[84138eca82c9]], [[2202954c09dc]]
- Run [[ca0f477fdded]] with `--diff <diff> --tasks <file>`, read the exit status, look in stderr for the input that failed, the `--tasks` file, and look for a changeset. — [[95f64ad8c7b6]]
- Run it again on the same file with `version: 1` and only `open` and `in_progress` statuses, and read whether the file is accepted. — [[84138eca82c9]], [[577c9d9d942a]]

## Edge Cases

### E3: Schema content across two builds

- [[913586a527f7]]
- [[cebf69b0667b]]
- With no runtime file system access, build the binary from the `schema` package source, call `ProjectSchema()` and store the SHA-256 hash of the result; build again from the same source, call `ProjectSchema()`, compute the hash, and compare the two hashes. — [[913586a527f7]]
