# Migration tests

## Setup

- [[4fb7ec7c5566]]
- [[607ebee45f29]]
- [[576ee789f844]]
- [[a84dda053d6e]]
- [[2c688b02f55f]]
- [[93272b639f90]]
- [[ad7c84590521]]
- [[fac1acbdbf0d]]
- [[bc83041fdb60]]
- [[8df6b520c704]]
- [[d3cf729160e2]]
- [[a71b2c86fb4a]]
- [[e1fee39b332d]]
- [[30f1db2b7e84]]
- [[b6fb94b89bc9]]

## Scenarios

### M1: Rename, stamp and unmoved ids

- [[3a1842e4bed0]]
- [[3fafc3bb9509]]
- [[86b815cd74f8]]
- **When** `spex migrate` is run, then `spex validate`. — [[3a1842e4bed0]], [[3fafc3bb9509]], [[86b815cd74f8]]
- **Then** migrate exits 0; no requirement carries `title` afterwards; `project.json` carries `spec_version: 2`, the current version; and `spex validate` is green. Every `id` is byte-identical to the input's. — [[3a1842e4bed0]], [[3fafc3bb9509]]

### M2: Undeclared arrays, removed entries and orphaned files

- [[0e4cae84f478]]
- [[8c821cfb0254]]
- [[ae00e0b4da53]]
- **When** `spex migrate` is run, then `spex validate`. — [[0e4cae84f478]], [[8c821cfb0254]], [[ae00e0b4da53]], [[17ea368d3f6e]]
- **Then** migrate exits 0. `alpha/module.json` has no `impl_sections` and `project.json` has no `milestones`; stdout lists, for each removed entry, its array, its name and — where it had one — the content file it orphaned, `alpha/impl_a.md` and `alpha/impl_b.md`, which are left on disk untouched. `spex validate` is green, with neither orphaned file read. — [[0e4cae84f478]], [[ae00e0b4da53]], [[17ea368d3f6e]]

### M3: Current report and no write on a second run

- [[2aad91715d52]]
- [[f7df66d9ba09]]
- **When** `spex migrate` is run again. — [[2aad91715d52]], [[f7df66d9ba09]]
- **Then** exit 0, stdout says the spec is already at the current format, and the tree is byte-identical. — [[2aad91715d52]], [[f7df66d9ba09]]

### M4: Current report and no write on a current spec

- **When** `spex migrate` is run. — [[2aad91715d52]], [[f7df66d9ba09]]
- **Then** exit 0 with the same already-current report as M3, and the tree is byte-identical, formatting included. — [[2aad91715d52]], [[f7df66d9ba09]]

### M7: Version 1, stamp and no units file

- [[9c80a31912d9]]
- [[3474e6b9090f]]
- **When** `spex migrate` is run, then `spex validate` and `spex diff --json` against a snapshot taken before the run. — [[9c80a31912d9]], [[3474e6b9090f]]
- **Then** migrate exits 0 and reports one change, `spec_version` stamped 2 in `project.json`; no other byte of the tree changes and no units file is written; `spex validate` is green, and the diff's only entry is the inert `meta/project` leaf. — [[3fafc3bb9509]], [[9c80a31912d9]], [[3474e6b9090f]], [[fac1acbdbf0d]]

## Edge Cases

### M5: An input with an authoring defect

- [[a1f7abe0ee50]]
- **When** `spex migrate` is run, then `spex validate`. — [[a1f7abe0ee50]]
- **Then** migrate exits 0 and performs the rename; `spex validate` reports the missing `preq_id` and nothing else. — [[56ee888cef95]], [[3a1842e4bed0]], [[a1f7abe0ee50]]

### M6: A tree with and without `.spex/`

- **When** `spex migrate` is run over both. — [[aa2630d67a07]], [[3b89fa606202]]
- **Then** both exit 0 with byte-identical trees under `spec/`, and the copy's `.spex/` is byte-identical before and after. — [[aa2630d67a07]], [[3b89fa606202]]
