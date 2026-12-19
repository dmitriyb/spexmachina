# Br integration test

## Setup

- [[01da2a77c25c]]
- [[cba156b7707e]]
- [[5a75891a1b81]]
- [[cb78a8a29854]]
- [[c95f6c99c802]]
- [[63fdec11a48b]]
- [[01da2a77c25c]]
- [[cba156b7707e]]
- [[b9e0f68b2416]]
- [[a72c54ff7e13]]
- [[cf640f474a46]]
- [[f43ced5fdeba]]
- [[ff9976019b85]]
- [[52c205d6b957]]
- [[2d7173cc15fc]]
- [[2dec6b7e8c77]]
- [[258af8bb68e7]]
- [[25d5ec6b794d]]

### Gate

- [[7e2607153974]]

### Harness

#### `scripts/apply-br_test.sh`

- [[88338951a19f]]

### Fixtures

- [[88ba6a90dbf6]]
- [[1cfa5bc592ad]]
- [[5a2a5edf2f9a]]
- [[94dde18cf39e]]
- [[6fcabfd35e18]]
- [[1ba613b29caa]]
- [[24da76acb0ce]]
- [[b337642172bf]]
- [[66c5fdbfc75b]]
- [[9d525803200f]]
- [[f2e0b74e1b78]]
- [[9cebd27a427f]]

### Non-Responsibilities

- [[de6950ebd304]]
- [[0025922fe92a]]

## Scenarios

### Export against a live sandbox

- Run `scripts/export-br.sh tasks.json`. — [[48460aec6af4]], [[ca0e186aac88]], [[9acc45548639]]

#### Assertions

- `tasks.json` validates against `schema/task-state.schema.json`. — [[c4ec7db0752b]]
- It lists the three unfinished tasks, each with the status `br list` reports, and neither closed one. — [[48460aec6af4]], [[ca0e186aac88]], [[9acc45548639]]
- `spex plan --tasks tasks.json` over a fixture diff exits 0. — [[7d7ee13c1727]]

### Full happy path

- Run `scripts/apply-br.sh` with a changeset containing 2 new creates, 1 close (removed), and 1 create for a modified node whose earlier task is finished. — [[cd86b48e4d76]], [[108c776cb2b4]], [[e0c372d934a7]], [[19de279d7e1e]], [[a6150e02569b]], [[5b3588553005]], [[24566006a82e]], [[afa0d6379fe3]]

#### Assertions

- The receipts hold 4 entries. — [[108c776cb2b4]]
- `br list --json` matches the expected tasks in count, statuses and labels. — [[cd86b48e4d76]]
- Each new task carries its `spex:<eid>` label, `<git_head>:<op_id>`. — [[e0c372d934a7]]
- The modified node's new task carries no dependency on its finished predecessor. — [[19de279d7e1e]]
- The closed task carries no new label. — [[a6150e02569b]]
- The receipts read top-level `complete`, `"version": 2`, and every entry keyed `task_id`. — [[5b3588553005]], [[24566006a82e]], [[afa0d6379fe3]]

### Partial run (injected failure)

- Run adapter against a changeset where one create op has an invalid priority (e.g., priority=-1) that br rejects. — [[ee22ad2d0323]], [[39f8ce7c60b6]], [[c7d419ceeff3]]

#### Assertions

- The bad op's receipt is `error` and the ops after it ran. — [[ee22ad2d0323]], [[39f8ce7c60b6]]
- Top-level status: `partial`. — [[c7d419ceeff3]]
- The succeeded ops' tasks are in br and the failed op's is not. — [[39f8ce7c60b6]]

### Re-run idempotency

- Run the happy-path changeset once. Capture the br state. — [[41fc3d15abbc]]
- Run it again with the same changeset. — [[776509e7042b]], [[41fc3d15abbc]], [[6a31aee4a7bb]]

#### Assertions

- The second run's receipts all read `status=ok`, `was_existing=true` on creates. — [[776509e7042b]], [[6a31aee4a7bb]], [[cbb1d466606c]], [[d47d91d1d788]], [[7e3c46100052]]
- The br state after the second run is byte-identical to the state after the first. — [[9d525803200f]], [[41fc3d15abbc]]

### Both ref shapes

- Assertions: each new task's `--deps blocked-by:<task-id>` names the task its ref resolved to. — [[81e118ac9432]], [[19de279d7e1e]], [[e79544f9db74]]

### Retarget

- Run the adapter with a changeset holding one retarget op aimed at the open task, whose `deps` name both tasks. — [[84e087c28b33]]

#### Assertions

- The open task carries the retarget op's `spex:<eid>` label. — [[0391e0078d8d]]
- The dependency it already carried is still present. — [[85f1418e64c4]]
- The newly named dependency is present. — [[84e087c28b33]]
