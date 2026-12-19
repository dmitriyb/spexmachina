# Obligation tests

## Setup

- [[8d665c260787]]
- [[c9713ac2a76e]]
- [[30c5f075e0d7]]
- [[a36daae68b92]]
- [[8c0987543679]]
- [[424df36c73ba]]
- [[8d665c260787]]
- [[8a7baf7f18ac]]
- [[ad565c11dcbf]]
- [[a4873a92517d]]
- [[30c5f075e0d7]]
- [[88f1aeb02776]]
- [[4051a2bd2605]]
- [[93fc3104f184]]
- [[fda9c7a24d48]]
- [[3df3bc8e36bf]]
- [[833eb5524e7a]]
- [[42ab76318f55]]
- [[b01bafab8003]]

## Scenarios

### O1: Obligations of an accepted write and the suppressed sweep

- [[6b7687c3b3d8]]
- [[a76cd0805988]]
- **When** `spex node add` is run with type `requirement`, module `alpha`, name `R2`, type field `functional` and preq_id P1. — [[6b7687c3b3d8]], [[a76cd0805988]]
- **Then** exit 0, and stdout carries an `obligations` array with one entry, the `incomplete_change` for `requirement R2 (…) added but not implemented by any component`; `spex diff --json` afterwards carries the same entry and no other error, and neither list names Comp1's or Comp2's leaf. — [[a4873a92517d]], [[a76cd0805988]]

### O2: Every component obliged by a meta move

- [[8f9720237856]]
- **When** `spex edge add` is run with source Comp2, field `implements`, target R1. — [[8f9720237856]], [[ac0b36ea879a]]
- **Then** exit 0, and `obligations` names Comp1's and Comp2's leaves, every component in `alpha` (no requirement changed). `spex diff --json` reports the same two entries (one computation). — [[8f9720237856]], [[ac0b36ea879a]], [[a4873a92517d]]

### O3: Obligations per pair and the suppressed sweep

- [[cf1057b5bee0]]
- **When** `spex edge add` is run with source Comp2, field `implements`, target R2. — [[cf1057b5bee0]], [[56ee888cef95]]
- **Then** exit 0, and the command's `obligations` names Comp1's and Comp2's leaves, O2's shape (before-state on disk). `spex diff --json` against the snapshot from before O1 reports one entry — `requirement R2 (…) added but component Comp2 content leaf unchanged` — and not Comp1's (suppressed sweep). The two lists are compared and differ (per pair). — [[56ee888cef95]], [[88f1aeb02776]], [[a76cd0805988]], [[cf1057b5bee0]]

### O4: A refusal's entries and their fix

- [[fb0ec042b15b]]
- **When** `spex node add` is run with type `component`, module `alpha`, name `Comp1` — a duplicate. — [[fb0ec042b15b]], [[4027cb8d7c04]], [[a3a8db065920]]
- **Then** non-zero exit, no file changed, and the error document carries the validator's `id` check message for the duplicate and a `fix` naming the existing node's id (duplicate refused). The parity copy, with the duplicate entry written by hand, is run through `spex validate` and its `check` and message are compared with the command's. — [[4027cb8d7c04]], [[8d665c260787]], [[a3a8db065920]]

### O5: No acceptable change refused and open findings

- [[c2bf89a34706]]
- **When** `spex node add` is run with type `requirement`, no module, name `Unfulfilled`, type field `functional`, priority `1` — a project requirement nothing derives from. — [[c2bf89a34706]], [[30c5f075e0d7]]
- **Then** exit 0 and the write lands; the `requirement_coverage` finding `spex validate` gives on the hand copy is looked for under `obligations` and found there (accepting direction). — [[30c5f075e0d7]], [[8a7baf7f18ac]]

## Edge Cases

### O6: A refusal writes nothing

- [[3fa92d26022a]]
- **When** the command runs. — [[3fa92d26022a]]
- **Then** non-zero exit, and every file of the tree is compared byte for byte with the fixture and found identical. — [[4027cb8d7c04]], [[3fa92d26022a]]

### O7: The stdout of [[574e8085f3c9]] and one document a run

- [[026efdba53c9]]
- [[d7728bdb2455]]
- **When** `spex profile show` is run. — [[026efdba53c9]], [[d7728bdb2455]]
- **Then** stdout is read as the profile document alone, with no `obligations` key, and no file changed. — [[026efdba53c9]]
