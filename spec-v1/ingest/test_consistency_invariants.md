# Consistency invariants

## Setup

- [[862ebe7af350]]
- [[6a8676257e8a]]
- [[6ba82b8b032f]]
- [[063468a9d541]]
- [[917e0dcddd3b]]
- [[f8cbb5f2afa6]]
- [[0e9621a2797a]]
- [[34cdd2657cba]]
- [[c1a29ba619be]]
- [[e3e4e93627be]]
- [[1d880ac7314f]]
- [[3b34d4e125b6]]
- [[beec93e62bd4]]
- [[d176ae62aaa6]]
- [[6ef307cee0a8]]
- [[ed37cb06d898]]
- [[ca031d3051ef]]
- [[a6b95bbbc612]]
- [[1d4da3270139]]
- [[e93a76f47f8d]]

### The invariants

- [[4ee057c5bdbd]]
- [[00a8aedee016]]
- [[830223908dde]]
- [[a3e03d55a5f7]]
- [[7d03461a12df]]
- [[21a47e1b1bba]]
- [[59ce64658966]]
- [[ae675040e4f4]]
- [[063468a9d541]]

### Happy Path

- [[80127fc3956a]]
- [[862ebe7af350]]
- [[ae675040e4f4]]
- [[063468a9d541]]

## Scenarios

### Invariant 1: a create with no referent

- Expected: a structured error naming the op; nothing appended. — [[9968becb3916]], [[6a8676257e8a]]

### Invariant 1: a double pairing

- Expected: an error naming the invariant; nothing appended. — [[6ba82b8b032f]], [[6a8676257e8a]]

### Invariant 2: a dangling reference

- Expected: refused with the error `"ingest: receipt references unknown event <eid>"`, naming the eid; nothing appended. — [[21a47e1b1bba]], [[ec1ed5c49feb]], [[6a8676257e8a]]

### Invariant 3: a re-run

- **When** the identical changeset+receipts pair runs again. — [[2b5158af774b]], [[59ce64658966]]
- Expected: the [[c2674677ac57]] equals the captured bytes and the run reports success. Assert via content equality, not just line count. — [[17f6e1d707cc]]

### Invariant 4: partial status

- Expected: the snapshot equals the pre-run baseline on disk, by content equality, and the [[c2674677ac57]] carries the ok ops' lines, ahead of the snapshot. — [[5c88d83c1157]], [[f68edb74575f]], [[a02cfd2f8942]]

### Invariant 4: complete status

- Expected: the snapshot is rewritten, its merkle root hash equal to one computed from the spec tree, in the run that appends the [[c2674677ac57]] lines. — [[ae675040e4f4]]

### One snapshot format across both writers

- [[cdedbde73f0d]]
- **When** the atomic write of [[f85bd2f94aeb]] produces one file and the `merkle` module's own in-place `Save` produces the other. — [[f85bd2f94aeb]], [[cdedbde73f0d]]
- **Then** the two files are byte-identical. — [[cdedbde73f0d]]

### Invariant 5: a schema-invalid line

- Expected: refused before the write, the error naming the violated constraint; the on-disk [[c2674677ac57]] untouched. — [[063468a9d541]], [[6a8676257e8a]]
- Expected: the line passes the schema and is refused by the encoder's profile check before the write, the error naming the kind; the [[c2674677ac57]] untouched. — [[2437c35021dc]]
- Rerun under a profile declaring `endpoint` and assert the line is appended. — [[6ce1df0a456b]], [[2437c35021dc]]

### Lineage

- [[f204eb8b8374]]
- Expected: the [[c2674677ac57]] holds both pairings, the earlier `task_created` with no `task_closed` after it, and the fold answers with the new task only. The test asserts the old line's presence, unclosed; no assertion demands it be gone or closed. — [[3a60af2f0f58]], [[0e431593facf]], [[f204eb8b8374]], [[a230e9f0bd58]]

### Invariant 1: a retarget pairing

- Expected: the clean run appends exactly the `modified` event plus its `task_retargeted`, no `task_closed` and no `task_created`; the variant is refused, naming the eid, nothing appended. A re-run of the clean pair appends nothing, and both lines validate before the write. — [[00a8aedee016]], [[c13516919221]], [[21a47e1b1bba]], [[ec1ed5c49feb]], [[59ce64658966]], [[063468a9d541]]

### Invariant 1: an absorbed batch

- Expected: the clean run appends two `modified` events and exactly one `refresh` receipt naming both eids and nothing else; the variant is refused before the write, its `absorbed` list checked as `for` is. — [[830223908dde]], [[7d03461a12df]]

### Invariant 1: a cleanup's self-minted removal

- [[92bd94665416]]
- Expected: exactly one `removed` event, its eid derived from the cleanup op's own `(git_head, op_id)`, and exactly one `task_created` naming it. A re-run of the pair appends nothing. — [[92bd94665416]], [[df18be29814f]], [[4ee057c5bdbd]], [[16590fea3307]], [[59ce64658966]]
