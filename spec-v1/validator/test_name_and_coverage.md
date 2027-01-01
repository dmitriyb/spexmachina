# Name and coverage tests

## Setup

- [[bdbd037b4a75]]
- [[69d919c98674]]
- [[5ee722c17ad3]]
- [[2cb7996122a1]]

### Naming conventions

- [[cd43ef30803c]]
- [[25279b4699df]]
- [[912e0080051a]]

## Scenarios

### CC1: a dropped coverage chain

- The input is a `spec/profile.json` identical to the default except that the coverage link from component to `test_section` is absent, over a fixture with an uncovered component. — [[662e3e697a6e]], [[b02b244f9fb0]]
- Run the validation pipeline under this profile and count the test-coverage errors. — [[b02b244f9fb0]]
- Run the validation pipeline over the same fixture under the default profile and read the test-coverage errors. — [[662e3e697a6e]], [[a9d72308506c]]

### CC3: a spec under its own profile and under the default

- [[30ab8cb7f7ca]]
- The input is a fixture spec authored against a deliberately different profile, with one type renamed and one coverage link dropped, and with the profile file in place. — [[4345cb3e0b29]], [[b02b244f9fb0]]
- Run the full validation pipeline, then run it again with the profile file removed. — [[4345cb3e0b29]], [[b02b244f9fb0]]
- Read the errors of both runs: the first, under the spec's own profile, reports zero errors; the second, under the default profile, fails with schema-conformance errors for the array of the renamed type and would report the coverage errors of the dropped link. — [[4345cb3e0b29]], [[b02b244f9fb0]]

## Edge Cases

### E1: the name check beside a schema failure

- The input is an `alpha/module.json` that fails schema validation, for example by missing required fields, but has a `name` field that mismatches `project.json`. — [[ec6d65d2d685]], [[25279b4699df]]
- Run both [[651d5315eebf]] and [[88dd4060cb44]] in the pipeline and read the errors of each. — [[ec6d65d2d685]]
