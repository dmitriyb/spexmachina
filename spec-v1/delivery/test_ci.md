# CI and Spec Gate Tests

## Setup

- [[9cb62121bc46]]
- [[1aa5da61c066]]
- [[ca21cafac56d]]

### Cases — trigger tiers

- [[96e932cdee68]]
- [[97c25975c80a]]
- [[cde15f18e9fa]]
- [[63889abfaf10]]
- [[dd302da3ab0f]]
- [[cd39b6965eca]]
- [[4681d965bda3]]
- [[69f6d115e59c]]
- [[a79c4981cb8b]]
- [[01f753831e4f]]
- [[62f40fc01773]]
- [[16acfbb43cb9]]
- [[6b72f9261b10]]
- [[10d436a65e2f]]
- [[c6cf53c604c5]]

### Cases — gate verdicts

- [[eae78dcb9c5d]]
- [[b794d077085f]]
- [[13153920ab27]]
- [[9f1726264b52]]
- [[74e4514def81]]
- [[3d458395ab60]]
- [[28e94695da74]]
- [[e504769c2614]]
- [[edd4aa819f75]]
- [[6a3e3b2d4e28]]
- [[be4b7755b857]]
- [[1a2981c39a04]]
- [[25dc0d05adb8]]
- [[03d0a81def78]]
- [[fa3f72b2942b]]
- [[68d6de2b1acd]]
- [[a34440070f70]]
- [[5d87d931c8c0]]
- [[8be28a775f5a]]

## Edge Cases

- a pull request changing only a file under `spec/`; find the gate job in its run. — [[6cd392aed699]]
- a pull request whose structural pass reports `valid` with a non-zero finding count; read the job's result. — [[274df7ab19d3]]
- a pull request whose spec declares a `derivation: pending` requirement; find the `pending_derivation` note in the job log and read the check's colour. — [[ed46df30f62a]]
