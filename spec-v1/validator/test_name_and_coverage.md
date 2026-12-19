# Name and coverage tests

## Setup

- [[8034df762a3f]]
- [[c8a155267108]]
- [[e3cd06a06ab1]]
- [[1f34496ceda2]]
- [[bca8773f8206]]

### Naming Conventions

- [[9cb249b06c95]]
- [[a4824399d857]]
- [[510caf7afa30]]

## Scenarios

### Declared Coverage Chain Scenarios

- [[3f5cffeb76c4]]
- [[39e33805c522]]

#### CC1: checks a dropped link dropping its check and the default test coverage chain

- [[537f817370bc]]
- [[37737ecac9f1]]
- **When** the validation pipeline runs. — [[537f817370bc]]
- **Then** zero test-coverage errors. The same fixture under the default profile yields the uncovered-component error unchanged (uncovered components reported). — [[55303dd58879]]

#### CC3: checks schemas composed from the resolved profile and only declared chains enforced

- [[eab68b3395d6]]
- **When** the full validation pipeline runs, then runs again with the profile file removed. — [[eab68b3395d6]]
- **Then** the first run reports zero errors; the second reports schema-conformance errors for the renamed type's array and would report the dropped link's coverage errors. — [[eab68b3395d6]], [[537f817370bc]]

## Edge Cases

### E1: checks the name check despite a schema failure and the name read from parseable JSON

- [[2fe3b7e0d90f]]
- [[60f8d1e31980]]
- **When** both [[651d5315eebf]] and [[88dd4060cb44]] run in the pipeline. — [[2fe3b7e0d90f]]
- **Then** both produce errors independently. — [[2fe3b7e0d90f]], [[60f8d1e31980]]
