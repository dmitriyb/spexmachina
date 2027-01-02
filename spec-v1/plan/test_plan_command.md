# Plan command tests

## Setup

- [[36781c2be309]]
- [[ad64ebb12183]]
- [[518a5d97d723]]
- [[b83e4f7fc602]]
- [[faecae34db5e]]
- [[800a1f663bbf]]
- [[469001c96f3d]]
- [[0bb5bde003a4]]
- [[b658c850fbb3]]

## Scenarios

### S1: A diff file to a changeset on stdout

- To test the full pipeline from a diff file to a changeset on stdout, take Setup's spec tree, [[c2674677ac57]], diff file `diff.json` and all-open task-state file `tasks.json`, and run `spex plan --proposal <ref> --git-head deadbeef --diff diff.json --tasks tasks.json`. — [[518a5d97d723]], [[faecae34db5e]], [[b83e4f7fc602]], [[0bb5bde003a4]]
- Capture stdout and parse it as JSON; read the `version`, the `git_head`, the proposal ref, the place of the epic and the order of creates and closes in the `ops` array, and the exit status. — [[283886bf2b34]], [[0cb4d1c400cc]], [[6bbf642238c6]], [[5bdeb4f987b2]]

### S2: The diff from stdin

- To test the diff input through a pipe, take S1's inputs with `diff.json` arriving on stdin rather than as a file path; run `cat diff.json | spex plan --proposal <ref> --git-head <sha> --tasks tasks.json`, and the same piped command with `--diff -`, and compare the output of both forms with that of S1 for identity. — [[96ff7959d1c5]], [[0e4cf248432e]]

### S3: The diff command piped into the plan command

- To test the composition of the pipeline, take S1's inputs with `snapshot.json` and `./spec` in place of the fixture diff file, so that [[d487fc9c4fa5]] produces the diff on stdin; run `spex diff --snapshot snapshot.json --spec-dir ./spec | spex plan --proposal <ref> --git-head <sha> --tasks tasks.json`, and check that the output is a valid changeset. — [[769a35bc757d]]

### S4: An empty diff

- [[1a3f370ca6d7]]
- Take S1's inputs with a diff of `{"changes": [], "errors": []}`; run once with the fold pairing an epic task and once with the fold pairing none, and read the exit status and the `ops` array of each run. — [[1a3f370ca6d7]]

### S5: A diff that carries errors

- Take S1's inputs with a diff JSON whose `errors` array carries two entries, an `incomplete_change` and a `surviving_name`, with their paths and related as identity hashes; read the exit status, stdout and stderr, and check whether matching, classification or composition ran. Two entries are what makes the assertion mean anything: a fixture with a single entry is satisfied by a command that prints one error and stops. — [[978742bcdc19]], [[98f5e5957bcd]], [[1033d7adf03d]]

### S6: Both decisions from the task-state file

- Take S1's inputs over one diff that modifies one tracked node and removes another, and run it against the one-unlisted, all-open and empty task-state variants in turn. The three runs differ in nothing but the task-state file, and the point of that is that the file is the whole of the tracker's contribution. — [[d42c4ef94a81]], [[0bb5bde003a4]]
- One-unlisted variant, with the unlisted task's node modified in the diff and the node of a second unlisted task removed: read the ops for the modified node, and the ops for the removed node with their reason. — [[aa4b018d0474]], [[c89dc67446d2]], [[28ca6feffebc]], [[9a925c7f9221]], [[af4643f53f57]]
- All-open variant, over the same diff: read the ops for the modified node and for the removed node, and look for a cleanup. — [[d26dfe3a8733]], [[af4643f53f57]]
- Empty variant, over the same diff: compare the output with that of the one-unlisted run. It is the same output, extended to every pairing. — [[c6ec3f872baa]], [[9d11aac25809]]

### S7: A claimed task

- Take S1's inputs with the one-in_progress task-state variant, which here has two claimed tasks, so that the list on stderr is proved complete, and with the nodes of both pairings modified in the diff; run S1, also with `--out`, and read the exit status, stderr, stdout and the `--out` path. — [[e0228c872c15]], [[1033d7adf03d]]
- Repeat the run with the claimed task's node removed rather than modified, and make the same assertions. — [[e0228c872c15]]

### S8: Changes marked in the absorb file

- Run S1 with S1's inputs plus an absorb file that marks one modified node, one with an open pairing; look for the node in the changeset's `ops`, for a retarget op too, and read its entry in the top-level `absorbed` array. — [[c02a5ef417fc]], [[383d8eb257ab]]
- Mark a node that the diff reports `added`, then one that it reports `removed`, then one that is absent from the diff; read the exit status, stderr and stdout of each run. — [[d5ccbcd57d5a]], [[1033d7adf03d]]
- Mark a node with an `in_progress` pairing; read the exit status, and look for a refusal and for the node's entry in the `absorbed` array. Then run the same fixture without the mark and read the exit status, which proves that the mark is what makes the difference. — [[c02a5ef417fc]], [[383d8eb257ab]], [[5bdeb4f987b2]], [[e0228c872c15]]

### S9: The required flags

- [[4a5bf5ec6da8]]
- Take S1's inputs with one required flag omitted per run: without `--proposal`, separately without `--git-head` or with a malformed SHA for it, and separately without `--tasks`, the run that pins this flag as required; read the exit status, stderr and the output of each run. — [[33d503c7cc78]], [[1396a52e17ec]], [[f4eb326d1248]], [[f3f3df3ba0ff]], [[0fba9ef0dddd]], [[1033d7adf03d]]

### S10: The atomic write to a file

- Take S1's inputs with `--out changeset.json`, where the path either holds a previous run's changeset or does not exist; read the file and stdout. — [[6faa5537c0cb]], [[f5d357eace70]]
- Kill the process mid-write, or simulate the failure, and compare the target path with what it held before the run, the previous run's changeset or nothing. — [[dede8faa99e0]]

### S11: Output across runs

- Hold S1's inputs fixed, the same diff, task-state file, [[c2674677ac57]] and `--git-head`; run S1 five times and compare all five stdout captures byte for byte. — [[0e4cf248432e]]

### S12: Exit codes

- Vary S1's inputs per case: valid, unreadable or malformed, contract-refusing, an empty plan-relevant list, and no project state at the resolved location. Run the valid inputs and read the exit status. — [[5bdeb4f987b2]]
- Unreadable or malformed inputs: run, one case at a time, with a missing diff file, with malformed JSON, and with a `--tasks` file that is missing, unreadable or schema-invalid; read the exit status and stderr. — [[f3f3df3ba0ff]], [[0fba9ef0dddd]]
- Run, one case at a time, with a claimed task whose node changed or was removed, an invalid absorb entry, an unresolvable dep, a dep cycle, a create whose kind the profile's plan-relevant list does not place, and a dep that points at a later layer's op; read the exit status and stderr. — [[85fd9da13609]], [[e0228c872c15]], [[d5ccbcd57d5a]], [[aff076ae4d8e]]
- A resolved profile whose plan-relevant list is empty: read the exit status, the create ops of the changeset and stderr. Run the same profile over a matched modified node whose earlier task is finished, and read the exit status and the order of the lines on stderr. — [[795ad558a81d]], [[0224930d5dd8]], [[79f9a2c71dee]], [[85fd9da13609]]
- No project state at the resolved location, where no snapshot was ever seeded: read the exit status and stderr. Repeat with a snapshot that is present but unloadable, and with a malformed line in the [[c2674677ac57]], and look on the stderr of both runs for the name of [[c318df455dcc]]. — [[0b28b369099d]], [[3c5cd63e6f2e]]

### S13: A malformed or empty diff document

- [[9590ab4a97ca]]
- [[351d212bd8ba]]
- To test a diff document that is itself malformed or empty, take S1's inputs with the diff replaced per case by a diff file holding `{"changes": [`, a diff file holding a bare array, `[{…}]`, a zero-length diff file, and zero bytes piped on stdin; read the exit status, stderr, stdout and the `--out` path. The first case is the malformed JSON of S12 aimed at the diff specifically, the one input that arrives on stdin and so has no filename to blame: read there what stderr names. — [[f3f3df3ba0ff]], [[0fba9ef0dddd]], [[9590ab4a97ca]], [[351d212bd8ba]], [[1033d7adf03d]], [[96ff7959d1c5]]

### S14: The tombstone of a removed node

- [[26e488f9dcc1]]
- [[2029350f5978]]
- Re-added under the same name: take S1's inputs with the [[c2674677ac57]] seeded with a node's `added` and `task_created`, then its `removed` and `task_closed`, and with a diff that reports that same identity hash as `added` again; read every op for the node, and the closes and deps of the changeset. — [[26e488f9dcc1]], [[c89dc67446d2]], [[65dbebc2d4ec]]
- A dead epic: take S1's inputs with the [[c2674677ac57]] seeded with a `registered` event and its epic `task_created`, then a `removed` event whose entry would collide with the epic's key in the lookup; read the epic op and the parent refs of the ops. With the tombstone in the lookup of [[b5bbdc05f7ef]] the run still exits with [[f5ad8c13d9d8]], so only an assertion on the parent refs catches it. — [[2029350f5978]], [[65dbebc2d4ec]]

## Edge Cases

### E1: A task-state file that cannot be read

- [[5ac0f8d67749]]
- Run with S1's inputs and `--tasks` naming a path that does not exist, and one that cannot be read; read the exit status, stderr and stdout. — [[5ac0f8d67749]], [[f3f3df3ba0ff]], [[1033d7adf03d]]

### E2: A task-state file without a known task, and one that fails its schema

- [[c6ec3f872baa]]
- Run with S1's inputs and a valid task-state file that lists no task the fold knows; read the exit status and compare the run with the empty-variant run of S6. — [[c6ec3f872baa]]
- In a second run, give a task-state file with a `closed` status, then one with an unknown version, then the raw tracker listing; read the exit status and stderr. — [[c8c8dd055758]], [[26b529bd920e]], [[752f29517d11]], [[f3f3df3ba0ff]]

### E3: A malformed absorb file

- [[48dd37e45c46]]
- To test a malformed absorb file, run with S1's inputs and an absorb file holding `{"broken":`, and in a second run with an absorb file one of whose entries has a `node` that is not a 12-hex string; read the exit status and stderr of each run. — [[f3f3df3ba0ff]], [[0fba9ef0dddd]], [[48dd37e45c46]]

### E4: Concurrent invocations

- [[07af687384cd]]
- Start two simultaneous runs that share one spec directory, one [[c2674677ac57]] and one set of inputs; read both exit statuses and compare the two outputs. — [[07af687384cd]]

### E5: A large diff

- [[ffa820980ad2]]
- [[1d6d174939f6]]
- [[99cef259e76f]]
- To test a large diff, run over a diff of 500 changed nodes across 20 modules and a task-state file listing 300 tasks. The run completes in under 5 seconds with valid JSON and correct op counts, and exits with [[f5ad8c13d9d8]]. — [[ffa820980ad2]], [[99cef259e76f]]
