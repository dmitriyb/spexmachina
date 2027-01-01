# Refresh mode tests

## Setup

- [[963273808e53]]
- [[77336da6f07a]]
- [[58613094844d]]
- [[e74438ee959d]]
- [[930b4958de50]]
- [[b8b59d5c5874]]
- [[f9c031ae3965]]
- [[02ad3808ea60]]
- [[53f9a7a19820]]
- [[71af1f73fd86]]

## Scenarios

### Content-only drift

- [[c593641a960c]]
- Edit content files of the fixture, as the handler-level tests do for this headline scenario, so that `beta/arch_handler.md` and `alpha/test_widget_logic.md` are modified relative to the snapshot and no other content changed, and call `runIngest("--mode", "refresh", "--changeset", "...", "--receipts", "...")`. — [[f65f3985b96f]], [[938c075c6e9e]]
- Read the exit status and the lines appended to [[c2674677ac57]], with the hashes of each event and the `absorbed` list of the receipt, compare the earlier lines, none of which is altered, with those before the run, and compare the snapshot with the current spec state. — [[6f3d5670f939]], [[38d04b703fdc]], [[4c2e71dd6b80]], [[e16bd17170ae]]
- Read what the `refresh` receipt records for the commit when `--git-head` was given and when it was not. — [[b4ce88d3891f]]

### Added task-producing leaf

- Edit the fixture to introduce a new content leaf of a task-producing kind, a new component referenced from `alpha/module.json`, so that the diff contains an `added` entry, and call `runIngest("--mode", "refresh", ...)`. — [[f65f3985b96f]]
- Read the exit status, the identity, name, kind, module and `after` hash that the new node's event in [[c2674677ac57]] carries and the receipt after it, and compare the snapshot with the current spec state. — [[6f3d5670f939]], [[38d04b703fdc]], [[4c2e71dd6b80]], [[e16bd17170ae]]

### Removed leaf with an unclosed pairing

- Edit the fixture to delete a leaf, a `data_flow` removed from `beta/module.json`, whose fold in [[c2674677ac57]] still shows a `task_created` with no `task_closed`, a precondition that the handler-level tests seed for the node about to be removed, and call `runIngest("--mode", "refresh", ...)`. — [[f58f50d1f35a]], [[8443f921a605]]
- Read the exit status, the kind and the `after` of the node's new event in [[c2674677ac57]] and the receipt after it. — [[6f3d5670f939]], [[38d04b703fdc]], [[4c2e71dd6b80]]
- Search the snapshot for the removed node. — [[e16bd17170ae]]

### Whole declared structural set

- Call `runIngest("--mode", "refresh", ...)` on the structural-set fixture. — [[b8b59d5c5874]], [[226f116e18b5]]
- Read the exit status, count the change events appended to [[c2674677ac57]], which are six, compare their ids with the `absorbed` list of the receipt, and compare the snapshot with the current spec state. — [[6f3d5670f939]], [[38d04b703fdc]], [[4c2e71dd6b80]], [[e16bd17170ae]]

### Added module envelope

- Edit the fixture to add a whole module, a new directory with its `module.json`, listed in `project.json`, so that the diff carries an `added` `meta` leaf, and call `runIngest("--mode", "refresh", ...)`. — [[a669b7bee756]]
- Read the exit status and the structured error on stderr, and compare [[c2674677ac57]] and the snapshot byte for byte with those before the run. — [[29755c7f608e]], [[4f6d9743aafe]]

### No-change spec

- Call `runIngest("--mode", "refresh", ...)` on the fixture left byte-identical to the snapshot; in a separate scenario, on the fixture of the normal-mode run on the same kind of drift, with the drift reverted and no new component; and again immediately after a refresh run that completed successfully and appended events, without spec edits between the runs. For each, read the exit status, for the first two also stdout, and compare [[c2674677ac57]] and the snapshot byte for byte with those before the call. — [[d59c7b55bfa2]], [[6f3d5670f939]], [[64e9d17cc571]], [[05d421c88a16]]

### Normal-mode run on the same kind of drift

- [[131a802abbc9]]
- On a fixture where one leaf drifted content-only and one new component has been added, run a normal-mode `runIngest` with a complete-status receipts file that contains the added component's create receipt. — [[592ce726a395]], [[689a4dc05ea0]]
- Read the lines appended to [[c2674677ac57]] for the added component, search them for the drifted leaf, and read the drifted leaf's hash in the snapshot. — [[592ce726a395]], [[56dd01febaee]], [[131a802abbc9]]

### Absorbable table of the resolved profile

- [[00741f9248cd]]
- Call `runIngest("--mode", "refresh", ...)` on the structural-set fixture once with no profile file and once with a `spec/profile.json` byte-identical to the default declaration, and compare what the two runs absorb. — [[981e224c0ae5]], [[226f116e18b5]]
- With a profile that declares an `endpoint` type and no absorbable entry for it, add an endpoint, run refresh, and read the exit status and the structured error on stderr. — [[125587b5a228]], [[29755c7f608e]]
- With a profile that declares `component` absorbable on removal only, run refresh on an added component and on a removed one, and compare the outcomes. — [[125587b5a228]], [[f65f3985b96f]], [[00741f9248cd]]

## Edge Cases

### Bootstrap guard

- [[436312572ef1]]
- Take an initialised project whose snapshot is present, be it the empty tree that [[063aeb01cdfe]] seeded or any later state, but whose [[c2674677ac57]] contains zero lines, and call `runIngest("--mode", "refresh", ...)`. — [[e91937b23448]]
- Read the exit status and stderr, and compare both files with those before the run. — [[e91937b23448]], [[4f6d9743aafe]]

### Non-empty changeset or receipts

- Give a changeset or a receipts file that contains any ops, call `runIngest("--mode", "refresh", ...)`, and read the exit status and stderr. — [[9357bb7c6496]], [[1c3cf4f1c47d]]

### Snapshot write failure mid-refresh

- Make the snapshot write step fail, with the filesystem error simulated by an unwritable target, and call `runIngest("--mode", "refresh", ...)`. — [[7a3ee8b18772]], [[947267488562]]
- Read the exit status and stderr, and compare [[c2674677ac57]] with its content before the refresh. — [[fd60a9364987]], [[7a3ee8b18772]]
