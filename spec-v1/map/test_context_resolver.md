# Context resolver tests

## Setup

- [[929885eb2bf9]]

### Fixture structure

- [[528a5e8f7b36]]

### Fixture events

- [[75d1d5395ae1]]
- [[abd67552848d]]

## Scenarios

### S1: Live component by identity hash

- On the fixture spec and [[c2674677ac57]], call `ResolveContext(specDir, journalPath, "aabbccddeeff")` with the identity hash of a live component. — [[1fb2b2b9aa42]], [[0fa39fa643cf]]
- `ContextResult.ArchFile` is `"spec/alpha/arch_parser.md"`. — [[65019546fcca]]
- `ContextResult.TestFiles` contains `"spec/alpha/test_components.md"`. — [[5683472cf887]], [[8f7e65ee4f6e]], [[528a5e8f7b36]]
- `ContextResult.FlowFiles` contains `"spec/alpha/flow_pipeline.md"`. — [[5683472cf887]], [[8f7e65ee4f6e]], [[528a5e8f7b36]]
- Read `ContextResult.ModuleFile` against `"spec/alpha/module.json"`. — [[39c8bc140955]]
- Read `Eid`, `Event`, `AfterHead` and `BeforeHead` against Parser's `added` event with `git_head` `beef0001`. — [[8f29e185f18b]], [[8e9b72eb102a]]

### S1b: Latest event of the lineage

- Extend the fixture [[c2674677ac57]] with a `modified` event for Parser (`git_head` `cafe9999`) and its `task_created` receipt, and call `ResolveContext(specDir, journalPath, "aabbccddeeff")`. — [[8f29e185f18b]]
- Compare the file set with that of S1. — [[bae1e1241993]]
- Read `Eid`, `Event` and `AfterHead` against the `modified` event with `git_head` `cafe9999`, and `BeforeHead` against the `added` event with `git_head` `beef0001`. — [[8f29e185f18b]]

### S1d: Retargeted task

- Extend the fixture [[c2674677ac57]] with a `modified` event for Parser (`git_head` `cafe9999`) and a `task_retargeted` receipt naming task `abc-123`, then with a second `modified` event (`git_head` `feed0002`) and another `task_retargeted` receipt for the same task. — [[512dddb0d988]]
- Call `ResolveContext(specDir, journalPath, "aabbccddeeff")`, or `ResolveContext(specDir, journalPath, "abc-123")`, and read the result. — [[512dddb0d988]], [[f78935c8bb85]]
- Compare the file set with that of S1. — [[bae1e1241993]]
- Read `BeforeHead`; the change event preceding the original `task_created` of `abc-123` is an `added`. — [[f26534a0a9e3]]
- Read `AfterHead`, `Eid` and `Event` against the second retarget, whose `modified` event has `git_head` `feed0002`. — [[512dddb0d988]], [[8f29e185f18b]]
- Compare the bracket with the `cafe9999`→`feed0002` increment of the second retarget. — [[512dddb0d988]]

### S1c: Live node without a task-bearing event

- On the fixture spec and [[c2674677ac57]], call `ResolveContext(specDir, journalPath, "ffeeddccbbaa")` with the identity hash of Builder. — [[80da7239abb2]]
- Compare the file set with the declarations of the spec, as in S1. — [[bae1e1241993]]
- Read `Eid`, `Event`, `BeforeHead` and `AfterHead` of the result. — [[80da7239abb2]]

### S2: Same node by task id

- On the fixture spec and [[c2674677ac57]], call `ResolveContext(specDir, journalPath, "abc-123")` with the task id of Parser, and compare the whole result with that of S1. — [[f78935c8bb85]]

### S5: Removed node

- With the removed node `999999999999` of the fixture [[c2674677ac57]], call `ResolveContext(specDir, journalPath, "999999999999")`, and read whether it returns an error and whether the result has file paths. — [[826978bb5f8b]], [[da2dee93670b]]
- Read `name` against `Widget`, `node_type` against `component`, `module` against `alpha`, `proposal` against `2026-08-01-task-journal` and `task_id` against `abc-777`. — [[da2dee93670b]]
- Read `eid`, `event` and `after_head` of the bracket against the `removed` event with `git_head` `cafe1234`, and `before_head` against the `added` event with `git_head` `beef0001`. — [[eaf8a4332749]]

## Edge Cases

### E2: Key unknown everywhere

- With a hash that appears in no `module.json` and in no event of the [[c2674677ac57]], call `ResolveContext(specDir, journalPath, "deadbeefdead")` and read the error. — [[a00938302cca]]
- Compare what E2 returns with what S5 returns for its removed node. — [[826978bb5f8b]], [[a00938302cca]]
