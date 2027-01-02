# Task matching tests

## Setup

- [[c826e645fe2f]]
- [[f3dad2b6445a]]
- [[08f0b4a5a380]]
- [[0a240b37d4b7]]

### Identity hash constants

- [[3b2e59da9882]]
- [[5cffd90d362e]]
- [[1a66158e4b1b]]

### Task-state artifact

- [[2a1c56a8bbb9]]
- [[e7f9fb1fcb10]]

### Pairings

- [[1b9d954c9cb4]]
- [[00c266e562d5]]
- [[3bb7db17fad5]]

### Merkle diff

- [[9929feca2fbd]]
- [[b8d30db33553]]
- [[672da1a3a872]]
- [[5db2496b8833]]

## Scenarios

### S4c: The status join and the matching of enriched pairings

- [[86ebd6da454a]]
- Take the pairings and the merkle diff of the setup, and a task-state artifact that lists spex-001 as `open` and spex-002 as `in_progress` and nothing else. Parse the artifact with [[80afb22dab75]], join the entries that it returns onto the fixture pairings as [[92ae9dab6d6d]] does, and hand the enriched pairings to [[972faea162a6]] with the fixture diff. — [[2115811359df]], [[6589a8973c90]]
- Assert that the matched entry for `SCHK_HASH` carries `open`. — [[2115811359df]], [[6589a8973c90]]
- Search the lists of [[972faea162a6]] for the pairing of `HASR_HASH`, which is not in the diff: it reaches none of them, so its status never leaks past matching. — [[35f62b7cbbdd]], [[44d9aef7de5c]], [[7596146b3cd8]]
- Then modify `HASR_HASH` in the diff and compare the status on its matched entry with the artifact's `in_progress`. — [[459945296a82]], [[6589a8973c90]]
- Look in the matched list for `HTST_HASH` (spex-003), which the artifact does not list, and read the status of its entry, checking for a `closed` value or an error in its place. — [[c46693ccc50e]], [[6589a8973c90]]

## Edge Cases

- [[a4e263852e5f]]
