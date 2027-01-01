# Conformance and content tests

## Setup

- [[c0e01783dafc]]
- [[b9153a8f71f0]]
- [[d221ee6d11ce]]

### Shared assertions

- [[3cc772cdb7ac]]
- [[e2a0fe2ca7f8]]
- [[f7e2df659ff6]]

## Scenarios

### S15: schema and content checks on multiple modules

- To check that the schema and content checks run on multiple modules, take a project with two modules, `alpha`, which is fully valid, and `beta`, whose `beta/module.json` has a schema violation and a missing content file, and call both `CheckSchema` and `CheckContentPaths`. — [[1f288fa2091d]], [[163ebd7edf35]]
- Count the errors of each call, one from each, and compare the file that the error of `CheckSchema` references with `beta/module.json`, and the path in the message of the error of `CheckContentPaths` with the missing file in `beta/`; no error references `alpha`. — [[5455e6ca632d]], [[163ebd7edf35]], [[bb54f4189ead]]

### S16: profile-composed schemas

- Take the baseline fixture plus a `spec/profile.json` declaring an additional module-scoped `endpoint` type, with an `endpoints` array in `alpha/module.json` that conforms to the envelope, and call `CheckSchema(specDir)`. — [[4345cb3e0b29]]
- Read the list that the call returns: the declared `endpoints` array is accepted. — [[4345cb3e0b29]], [[37af6f02a8d5]]
- Remove the profile file and run again: there is one `additionalProperties` error at `alpha/module.json`, because the default profile does not declare the `endpoint` type. — [[4345cb3e0b29]], [[ebdac9aef954]]

### S17: malformed profile

- Take the baseline fixture plus a `spec/profile.json` that is not valid JSON and run the validation pipeline. — [[9dc1710fa607]]
- Count the errors that the pipeline returns, which is one, and the schema-conformance errors among them, which is zero, and look in the one error for `spec/profile.json` and the parse defect. — [[9dc1710fa607]]

### S18: declared content-bearing types

- Take a `spec/profile.json` declaring an `endpoint` type that requires a content leaf, with an endpoint in `alpha/module.json` whose `content` names a missing file, and call `CheckContentPaths(specDir)`. — [[c48cd773d9af]]
- Read the `path` of the one `content` error that the call returns against the declaration of the endpoint. — [[163ebd7edf35]], [[8158341175ad]]

### S19: units files against the composed units schema

- Take a fixture spec at `spec_version` 2, otherwise valid, whose module `alpha` carries a `claims.json` beside its `module.json`, whose module `beta` carries none, and whose project `claims.json` holds one `exit_code` unit. — [[1f288fa2091d]], [[aa86512f8a32]]
- Take also three copies of the fixture, each breaking the shape of one unit against the composed units schema: a unit of `alpha` with `kind` `remark`, a `term` of `alpha` with `retired` given as a string instead of a list, and the project's exit code with `value` given as a string. — [[1f288fa2091d]]
- Run [[528f91e5fb7d]] over the fixture, over each broken copy, and over each copy with the field restored. — [[1f288fa2091d]], [[aa86512f8a32]]
- Read the exit status of each run, and count the `check: "schema"` entries of each broken copy, which is exactly one. — [[1f288fa2091d]], [[61b08653f7cb]], [[61f44569d179]]
- Compare the `path` of that entry, in which `<index>` is the index of the unit, with `alpha/claims.json:/units/<index>/kind` for the `kind` copy, with `alpha/claims.json:/units/<index>/retired` for the `retired` copy and with `claims.json:/units/0/value` for the `value` copy. — [[5455e6ca632d]]
- Look in the reports of all these runs for an entry that names `beta`. — [[aa86512f8a32]]
