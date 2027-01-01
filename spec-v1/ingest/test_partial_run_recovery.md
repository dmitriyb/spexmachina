# Partial run recovery tests

## Setup

- [[39725e08d11a]]
- [[e9c466058f56]]
- [[66791c4a35de]]
- [[6bb46491ce92]]
- [[aa0fb444acc8]]

## Scenarios

### Run 1

- Run `spex ingest --changeset changeset1.json --receipts receipts1.json`, read the exit code, and compare the snapshot with its content before the run. — [[5196f7a1bbbd]], [[6f3d5670f939]], [[689a4dc05ea0]]
- After Run 1, read in [[c2674677ac57]] the change events and `task_created` receipts of A and B with their task ids. — [[5196f7a1bbbd]], [[592ce726a395]]
- After Run 1, read in [[c2674677ac57]] the `removed` event of the removed node that the close names, and its `task_closed`. — [[5196f7a1bbbd]], [[c0d68ae0c12b]]
- After Run 1, search [[c2674677ac57]] for any event or receipt of C. — [[74549cc07088]]

### Run 2

- Re-run the pipeline in the order [[d487fc9c4fa5]], [[ca0f477fdded]], the adapter, [[3589714e50f8]]. — [[b72acf7a45a2]]
- Read the changeset of the new plan run for any op besides C's create: A and B are already tracked, because their open pairings' events record the same `after` hashes that the unchanged leaves still carry. — [[b72acf7a45a2]]
- Read the label of C's create in the changeset of Run 2. — [[16239612137b]]
- The adapter creates C fresh, with `was_existing=false` in its receipt; after the ingest of Run 2, read C's change event and `task_created` receipt in [[c2674677ac57]]. — [[592ce726a395]]
- After Run 2, compare the A and B lines of [[c2674677ac57]] with their Run-1 form: they are byte-identical. — [[a70bd19cc8e0]]
- After Run 2, compare the snapshot file with the one that Run 1 left. — [[689a4dc05ea0]]
- After Run 2, parse the written snapshot and compare its merkle root hash with a value computed independently from the spec tree. — [[689a4dc05ea0]], [[a77b77a4b42f]]

## Edge Cases

### Partial run with adapter-side duplicates

- The adapter, mid-run, died after creating C in the tracker but before writing receipts; re-run the dead run's changeset unchanged, with the adapter mocked to return `was_existing: true` for C's receipt, and for A and B alike. — [[16ce07ac14ec]]
- The receipts of this re-run land complete; ingest them and read in [[c2674677ac57]] the pairings of A, B and C and the task id that C's carries; the run ends with no error, and the tracker holds no duplicate task. — [[5196f7a1bbbd]], [[3cf4669d247b]]
