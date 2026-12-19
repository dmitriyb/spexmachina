# Plan command tests

## Setup

- [[384a0e19e8be]]
- [[6f6e46f1e902]]
- [[ce823918cf9d]]
- [[24190c422170]]
- [[2c1c189a7588]]
- [[51380a7e7f1c]]
- [[5f0f7e01b281]]
- [[39cfce46766d]]
- [[e817c1018b0e]]
- [[f513bf8e93ce]]
- [[d3fb87424a32]]
- [[4684c4c7240d]]
- [[7bba9bd1809b]]
- [[56e9e87478db]]
- [[6dc09ecb1643]]
- [[29fe3e3af539]]
- [[64e1cd11d9dc]]
- [[8964cfa4500c]]
- [[35d76e014f91]]
- [[8245cf5c01dd]]
- [[e28c43e7562c]]
- [[9bd8bdd490a8]]
- [[f90a0807c06b]]
- [[4936f6cd0587]]
- [[326b1a696973]]
- [[0885e5bd9e8e]]
- [[6c3470191144]]
- [[95647708dc07]]
- [[9fc8d10829e2]]
- [[e2d5ad6c9eef]]
- [[726c40b8cd65]]
- [[c9ba0065a089]]
- [[993b7c25a752]]
- [[d65c25c71289]]
- [[2f02a63ecbe6]]
- [[f937af1f3e2e]]
- [[e7d679fcb2b5]]

## Scenarios

### S1: A diff file to a changeset on stdout

- [[5a775da01f8a]]
- [[7e035f4d746b]]
- Capture stdout. Parse the output as JSON. Assert `"version": 4`, `git_head` as given, the proposal ref, and an `ops` array with the epic first and creates, then retargets, then closes. Assert exit code 0. — [[d74c862ebaff]], [[2d59a6d77833]], [[509015f449f3]], [[431df0828490]], [[39e24800f042]], [[fb0399741915]]

### S2: The diff from stdin or by path

- `cat diff.json | spex plan --proposal <ref> --git-head <sha> --tasks tasks.json`, and the same with `--diff -`. Assert output identical to S1 in both forms. — [[2c1c189a7588]]

### S3: spex diff piped into [[ca0f477fdded]]

- [[e41d17035896]]
- [[3dd452bddaa1]]
- Assert the output is a valid changeset, per no intermediate document. — [[e41d17035896]]

### S4: An empty diff, with an epic create or an existing epic task

- [[b9ea0b55f0d4]]
- [[f711cad68d81]]
- Assert exit 0 in both runs, and a changeset carrying the proposal epic op when the fold pairs none, otherwise an empty op list. — [[b9ea0b55f0d4]]

### S5: A diff carrying errors

- [[17639ba08417]]
- Assert exit 1 and stdout empty, per the refusal's exit; stderr carrying both entries, per every entry printed; and no matching, classification or composition run, per the refusal's place. — [[805988b14892]], [[b4072613ebbb]], [[17639ba08417]]

### S6: Both decisions from the task-state file

- [[60ff46cefeff]]
- Unlisted variant: assert the modified node yields one plain create with no close beside it, and the removed node a cleanup create with reason `Code cleanup: <module>/<node>` and no close. — [[8eb6a957815c]], [[12ff59a8d207]], [[81ffac40e597]], [[fafe85a66c0d]], [[8c5f403d518f]]
- All-open variant over the same diff: assert the modified node yields a retarget, the removed node a close, and no cleanup. — [[87e3c894b772]], [[990882839188]]
- Empty variant: assert the same output as the unlisted run, per an empty artifact and its legality. — [[11b6849de8a8]], [[758e8e872eb3]]
- [[c0db8b8745d9]]

### S7: A claimed task's changed node and a claimed task's removed node

- [[29ac67a0d123]]
- [[042794c20ad6]]
- Run S1 against the claimed variant. Assert: — [[29ac67a0d123]], [[042794c20ad6]]
- Exit code 2, per the refusal's exit. — [[5c5ffdbd5a18]]
- stderr names both claimed tasks, per every claimed task named. — [[c5665195194d]]
- stdout is empty and no changeset is written, `--out` included, per no partial changeset. — [[249cd37778e3]]
- Repeat with the claimed tasks' nodes *removed* rather than modified and assert the same refusal. — [[042794c20ad6]], [[5c5ffdbd5a18]]

### S8: Changes marked in the absorb file

- [[3a61720f57a1]]
- Assert the changeset's `ops` carry nothing for that node, per a marked node's ops, and the top-level `absorbed` array carries its entry, per the absorbed array and the entry's fields. — [[3c61ec5cdd04]], [[6be251807cbc]], [[c205cc8b163c]], [[7355a7f6edc9]]
- Mark a node the diff reports `added`, then one it reports `removed`, then one absent from the diff: assert each run exits 2 naming the node with stdout empty, per the mark's refusal and its exit. — [[995edb29d230]], [[833b65733008]]
- Mark a node with an open pairing: assert it is absorbed with no retarget op. — [[c6701b4ddc25]], [[3c61ec5cdd04]]
- Mark a node with an `in_progress` pairing: assert it is absorbed with exit 0, per a marked node's path; run the same fixture without the mark and assert exit 2. — [[c6701b4ddc25]], [[29ac67a0d123]]

### S9: The required flags

- [[319182d89736]]
- Assert each run exits 1 with stderr naming the flag, per malformed input, the git HEAD check and a run without --tasks, and writes no output, per no partial changeset. The `--tasks` arm checks no default for a missing artifact. — [[66eb42802d00]], [[05ec64c58734]], [[4867eedc7870]], [[871ca3d870f1]], [[249cd37778e3]]

### S10: The atomic --out write

- [[c3505d7908b7]]
- Assert the file is written and stdout left empty, per the output sink. Kill the process mid-write (or simulate the failure) and assert the target path holds the previous run's changeset, or nothing where there was none, per no splice and no partial changeset. — [[7d28790eb3ec]], [[c3505d7908b7]], [[6de6fa940292]], [[249cd37778e3]]

### S11: Byte-identical output

- [[c4466be79a4a]]
- Run S1 five times. Assert all five stdout captures are byte-for-byte identical. — [[c4466be79a4a]]

### S12: Valid inputs, malformed inputs, contract refusals, an empty plan-relevant list and an uninitialised or broken project

- [[c5e4af44a494]]
- [[a0b62fd98afe]]
- assert exit 0. — [[fb0399741915]]
- Unreadable or malformed inputs (a missing diff file, malformed JSON, a missing, unreadable or schema-invalid `--tasks`): assert exit 1 with stderr naming the input, per malformed input, an unreadable --tasks file and a schema-invalid --tasks file. — [[66eb42802d00]], [[05ec64c58734]], [[dc1e98297f44]]
- Contract refusals (a claimed task's node changed or removed, an invalid absorb entry, an unresolvable dep, a dep cycle, a create whose kind the profile's plan-relevant list does not place, a dep pointing at a later layer's op): assert exit 2 with stderr naming the spec_node_ids, kinds or tasks implicated, per a claimed task's refusal, an invalid absorb entry, an unresolvable dep, a dep cycle, a kind not placed, a later layer's dep and the refusal's stderr. — [[29ac67a0d123]], [[042794c20ad6]], [[a706d16040c6]], [[eab5b8cfea0f]], [[3739e631e841]], [[01a56ae34889]], [[c5665195194d]], [[5c5ffdbd5a18]], [[d5121d0704c7]], [[42ae5ab1bf28]], [[a3887928e12b]], [[33200ffc645a]], [[f67213ba74ee]], [[07a7dd662531]]
- A resolved profile whose plan-relevant list is empty: assert exit 0 with the changeset written, per the empty list, no create for any node kind while the proposal epic and any cleanup create remain, per the layers left, and one stderr warning, per the warning. Over a matched modified node whose earlier task is finished, assert exit 2 naming that node's kind, per the owed create, with the warning still emitted. — [[c5e4af44a494]], [[59b2e08c5056]], [[e33a75c8fac2]], [[33200ffc645a]], [[8eb6a957815c]]
- assert the not-a-spex-project code with stderr naming `spex init`, per the fix named. A present but unloadable Snapshot, and separately a malformed [[c2674677ac57]] line: assert the same code with stderr naming `spex doctor`, never exit 1, per no exit 1 and the pre-flight's place; for the malformed line, assert stderr also names its line number. — [[a0b62fd98afe]], [[f2621ab8f083]], [[3acdae0328e5]], [[6c3a67401e43]]

### S13: A malformed or empty diff document

- [[37b33b46cac2]]
- `{"changes": [` in the diff file: assert exit 1, stderr naming the diff as the input that failed, stdout empty. — [[66eb42802d00]], [[05ec64c58734]]
- A bare array (`[{…}]`) in the diff file: assert exit 1, per the diff document's shape. — [[66eb42802d00]], [[51380a7e7f1c]]
- A zero-length diff file, and separately zero bytes piped on stdin: assert exit 1; the empty diff, `{"changes": [], "errors": []}`, is S4's. — [[66eb42802d00]]
- In every case assert nothing is written, `--out` included, per no partial changeset and no changeset on a build error. — [[249cd37778e3]]

### S14: A removed node's tombstone

- [[fb842267a1fe]]
- [[43db6300d5d0]]
- **Re-added under the same name.** Seed a node's `added` + `task_created`, then its `removed` + `task_closed`; the diff reports that same identity hash as `added` again, per a re-add's hash. Assert the changeset carries exactly one plain create for it, with no close against the earlier task and no dep naming it, per a re-add as new work, no close and no dep on the finished task. — [[5ba072553803]], [[2766cf5a80ae]], [[74d7adbd6577]], [[12ff59a8d207]], [[a7a0de572d6f]]
- **A dead epic.** Seed a `registered` event and its epic `task_created`, then a `removed` event whose entry would collide with the epic's key in the lookup. Assert the run resolves its epic, per a same-run epic or an existing epic task as the fold state calls for, and that no op is parented at a finished task id. — [[6ddcd3b2ead2]], [[abc3289a64de]], [[f711cad68d81]]

## Edge Cases

### E1: A --tasks file that cannot be read

- Assert exit 1, stderr beginning `plan: read tasks:` and wrapping the underlying file error, per the failure's prefix, and stdout empty. — [[66eb42802d00]], [[d40cf69f9734]]

### E2: A task-state file naming no task the fold knows and a schema-invalid one

- Assert the first run exits 0 with the output of S6's empty-variant run, per an empty artifact. Assert each schema-failing file exits 1 naming the violated constraint, per a status outside the enum, a version other than 1 and the tracker's raw listing. — [[11b6849de8a8]], [[66eb42802d00]], [[dc1e98297f44]], [[56e57d856a7a]], [[bef384de98ba]], [[e59572c68b9f]]

### E3: A malformed absorb file

- Assert `{"broken":` exits 1 with a parse error naming the file, per malformed input; assert the entry whose `node` is not a 12-hex string exits 2 naming that node, per an invalid entry's exit and the node named. — [[66eb42802d00]], [[05ec64c58734]], [[3739e631e841]], [[eab5b8cfea0f]], [[d5121d0704c7]]

### E4: Concurrent invocations

- [[b8bbe2d981a5]]
- Assert both runs exit 0 with identical output, per identical inputs, identical output. — [[c4466be79a4a]]

### E5: A large diff

- Assert the run completes in under 5 seconds with valid JSON, correct op counts and exit 0. This is a smoke test on a realistic shape, not a performance contract: no leaf promises a complexity bound, and it fails only when something has become pathological. — [[92ae9dab6d6d]], [[c37476ae7236]]
