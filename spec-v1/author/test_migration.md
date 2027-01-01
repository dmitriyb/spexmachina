# Migration tests

## Setup

- [[7bee37dd9180]]
- [[1a9aebf4c925]]
- [[9354ea85a14c]]
- [[a4bc244ff6dc]]
- [[b7f78d0a47bb]]
- [[6bee4c46e79f]]
- [[14842517b5a5]]
- [[f1c1ce2e7695]]

## Scenarios

### M1: The title-to-name rename

- Over `tmp/titled/`, [[e205f67eb446]] is run, then [[528f91e5fb7d]]. — [[c3bcec58586d]], [[9df4450e7b6d]]
- The exit status of the migration is read, and its report is read for every requirement of the fixture. — [[d1516d2a8e04]], [[b18e8336febd]]
- The keys of every requirement and `spec_version` in `project.json` are read, and every `id` is compared byte for byte with the input's. — [[c3bcec58586d]], [[4deea52474d6]], [[dd7dafdade65]]
- The result of [[528f91e5fb7d]] over the migrated `tmp/titled/` is read, which is green. — [[9df4450e7b6d]]

### M2: Undeclared arrays and their orphans

- Over `tmp/legacy/`, [[e205f67eb446]] is run, then [[528f91e5fb7d]]. — [[ca77edbf000f]], [[61dc2b6fc32b]]
- The exit status of the migration is read, and `alpha/module.json` is searched for `impl_sections` and `project.json` for `milestones`. — [[ca77edbf000f]], [[b18e8336febd]]
- Stdout is read for every removed entry and for the orphaned content files `alpha/impl_a.md` and `alpha/impl_b.md`, and both files on disk are compared with the input's. — [[88a51ce646d7]], [[bd8e6aa916df]]
- With both orphaned files on disk, the result of [[528f91e5fb7d]] is read, which is green. — [[61dc2b6fc32b]], [[9df4450e7b6d]]

### M3: A second run

- Over `tmp/titled/` after M1, [[e205f67eb446]] is run again. — [[581f4c3cffa4]]
- The exit status is read, stdout is read for the report on the spec's format, and the tree is compared byte for byte with the tree before the run. — [[581f4c3cffa4]], [[b18e8336febd]]

### M4: A current spec

- Over `tmp/current/`, [[e205f67eb446]] is run. — [[581f4c3cffa4]]
- The exit status is read, the report is compared with that of M3, and the tree, formatting included, is compared byte for byte with the tree before the run. — [[581f4c3cffa4]], [[b18e8336febd]]

### M7: From version 1

- A snapshot is taken, then over `tmp/v1/` [[e205f67eb446]] is run, then [[528f91e5fb7d]] and [[d487fc9c4fa5]] with `--json` against that snapshot. — [[4deea52474d6]]
- The exit status of the migration is read, and its report is read for the stamp and for any other change. — [[4deea52474d6]], [[b18e8336febd]]
- Every byte of the tree besides the `spec_version` stamp in `project.json` is compared with the input's, and the tree is searched for a units file. — [[4deea52474d6]], [[428555812e00]]
- The result of [[528f91e5fb7d]] over the migrated `tmp/v1/` is read for any error, and the diff for any entry besides the inert `meta/project` leaf. — [[9df4450e7b6d]], [[4deea52474d6]]

## Edge Cases

### M5: An input with an authoring defect

- Over `tmp/titled/` with one module requirement additionally lacking `preq_id`, [[e205f67eb446]] is run, then [[528f91e5fb7d]]. — [[86ed0e25842c]]
- The exit status of the migration, its report and the keys of every requirement are read. — [[86ed0e25842c]], [[c3bcec58586d]], [[b18e8336febd]]
- The result of [[528f91e5fb7d]] over the migrated tree is read, which reports the missing `preq_id` and nothing else. — [[86ed0e25842c]], [[9df4450e7b6d]]

### M6: With and without an initialised project

- Over `tmp/legacy/` and over a copy of it that carries a healthy `.spex/`, [[e205f67eb446]] is run. — [[76873242d95a]], [[8743af9e9963]]
- The exit status of both runs is read, and the two trees under `spec/` are compared with each other byte for byte. — [[76873242d95a]], [[1e785de2f5b2]], [[b18e8336febd]]
- The copy's `.spex/` is compared byte for byte before and after the run. — [[8743af9e9963]], [[76873242d95a]]
