# Snapshot tests

## Setup

- [[b22fc460833e]]
- [[052a61b37fd1]]
- [[50b8158d5aa5]]
- [[06dba078db91]]

## Scenarios

### S5: Load of a snapshot produced from a real spec tree

- With a full spec directory fixture, `project.json`, `module.json` and content files, write the snapshot of its current tree with `Save`, passing a fixed `createdAt`. — [[052a61b37fd1]], [[f7d7de5df161]], [[f3c426c6c1b9]]
- Read the snapshot, produced from this real spec tree, back with `Load`. — [[598ef00c060f]]
- Compare the structure and the hashes of the loaded tree with those of the computed tree. — [[899e509b9a8e]]
