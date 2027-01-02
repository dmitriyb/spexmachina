# Br integration test

## Setup

- [[bba010d1fb25]]
- [[904c49782efc]]
- [[6f8e4bfc4d38]]
- [[c98dff86bfdc]]
- [[4086e54d5e20]]
- [[36d0c51c5c77]]
- [[14c550491ab7]]
- [[91a65067a9b3]]

### Harness

- [[7d9c47bdbb4b]]
- [[22eb3985c763]]
- [[0560f4435827]]

### Fixtures

- [[b13b55b272f5]]
- [[ca2e72ae26fb]]
- [[ef109eda24a8]]
- [[da90bf9695a1]]
- [[85cd07223c0c]]
- [[72ab29db29f0]]

## Scenarios

### Export against a live sandbox

- Seed the sandbox with two open tasks, one claimed (`in_progress`) task and two closed tasks, and run `scripts/export-br.sh tasks.json`. — [[011b5c2f1dd6]]
- Validate `tasks.json` against `schema/task-state.schema.json`. — [[54eb069e9b8e]]
- Compare the entries of `tasks.json` with the three unfinished and the two closed tasks of the seed, and with the statuses that `br list` reports. — [[715097fc6e1a]], [[ed5eaab04853]]
- Run [[ca0f477fdded]] with `--tasks tasks.json` over a fixture diff and a fixture [[c2674677ac57]]; it exits 0. — [[41b11b2ada97]], [[54eb069e9b8e]]

### Full happy path

- Seed the sandbox with a fake proposal epic and a handful of feature tasks, analogues of existing [[c2674677ac57]] pairings, and run `scripts/apply-br.sh` with a changeset that contains 2 new creates, 1 close, of a removed node, and 1 create for a modified node whose earlier task is finished. — [[d31d5908d5bf]], [[bbd08337feb3]], [[da90bf9695a1]]
- Compare the receipt entries with the 4 ops of the changeset. — [[a02870d9573d]]
- Compare the output of `br list --json` with the expected tasks in count, statuses and labels, the `spex:<eid>` label of each new task among them. — [[d31d5908d5bf]], [[bbd08337feb3]], [[720d31b70c62]]
- Read the dependencies of the modified node's new task and look for its finished predecessor. — [[d33607bda339]]
- Compare the labels of the closed task with those it had before the run. — [[a6c09d07cfb7]], [[b9a4c5b3215b]]
- Read the top-level `status` and `version` of the receipts and the key of the task id in every entry. — [[49d652ac9a21]], [[00b98d484371]]

### Partial run, with an injected failure

- Inject a failure: run the adapter against a changeset of three create ops, of which one has an invalid priority that `br` rejects, for example `priority=-1`. — [[954d4177a77f]], [[85cd07223c0c]]
- Read the receipt entries of the ops before the bad one, of the bad one and of the ops after it; this pins the adapter's documented policy on continuing or halting after a failed op. — [[795c70e6d79f]], [[954d4177a77f]]
- Read the top-level status of the receipts. — [[49d652ac9a21]]
- Look in `br` for the traces of each successful op and of the failed one; the failed one left none. — [[d31d5908d5bf]], [[795c70e6d79f]]

### Re-run idempotency

- The `rerun_idempotency/` seed runs the happy-path changeset once against the sandbox of the happy path, and then snapshots the state of `br`. — [[b13b55b272f5]]
- Run the adapter again with the same changeset. — [[6eff973dff12]], [[1bc055445f43]]
- Read, in the receipts of the second run, the `status` of every entry and `was_existing` on the creates, and look at which branch the closes took. — [[6eff973dff12]], [[1bc055445f43]]
- With the fixture's `verify.sh`, diff that snapshot against the state of `br` after this second run, the harness's: the two are byte-identical. — [[6eff973dff12]], [[1bc055445f43]]

### Both ref shapes

- With the `both_ref_shapes/` seed, plant one open task in the sandbox, and run the adapter with a changeset that mixes an op ref, from a new task to a new task, and a task ref to the planted task, listed as open. — [[060081db23cb]], [[b13b55b272f5]]
- Compare the `--deps blocked-by:<>` of each new task with the task that its ref resolves to. — [[92c870aba627]], [[bd78a00ee32d]], [[1654124454e4]]

### Retarget

- With the `retarget/` seed, create in the sandbox one open task, the one dependency that it already carries, and a second task that the retarget adds as a new dependency. — [[b13b55b272f5]]
- Run the adapter with a changeset that holds one retarget op aimed at the open task, whose `deps` name both tasks, the one already carried and the new one, so that the add-only skip is exercised alongside the add. — [[148c519fd6b8]]
- Look for the `spex:<eid>` label of the retarget op on the open task. — [[3c5c218b12ec]]
- Look on the open task for the dependency it already carried and for the newly named one. — [[148c519fd6b8]]
