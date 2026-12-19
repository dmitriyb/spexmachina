# Snapshot tests

## Setup

- [[ec7590d82318]]
- [[78ee3587190a]]
- [[5460b4f6c1ae]]
- [[80bdb8e66264]]
- [[99d4e72bc664]]
- [[292949e5bdb9]]
- [[77b41099fe17]]
- [[e874bb72dc97]]

## Scenarios

### S5: The round trip of a snapshot built from a real spec tree

- **When** `BuildTree` is called to compute the current tree — [[dfe1467b7a4b]]
- **And** `Save` writes the snapshot with a fixed `createdAt` — [[32bbee7c1af8]]
- **And** `Load` reads the snapshot back — [[32bbee7c1af8]]
- **Then** the loaded tree is structurally and hash-identical to the computed tree — [[ec7590d82318]]
