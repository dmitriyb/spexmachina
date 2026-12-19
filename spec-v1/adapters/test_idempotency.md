# Idempotency tests

## Setup

- [[363ac0db1c8d]]
- [[7364b57e99bd]]
- [[1fc87effc1ea]]
- [[9acc45548639]]
- [[9cebd27a427f]]
- [[f99cb808a447]]
- [[457ba29094d4]]
- [[7b87e048855a]]
- [[7511a27c2d02]]
- [[53e8797dbe3b]]
- [[94cbe9754716]]
- [[7e2607153974]]
- [[b4a88a55672e]]
- [[00f6a0d6211e]]
- [[a8b3d156865d]]
- [[99a1b7d6a69b]]
- [[ff8e0b7ed3f9]]
- [[9572b3d4f1b2]]
- [[6f75949cace7]]
- [[f087e4ac435d]]
- [[754a7ec01842]]
- [[19d8280057af]]
- [[b80525a6ed9b]]
- [[da673764f726]]
- [[1eb3ae67d5d3]]
- [[a59fa2ecb858]]
- [[e60b0ecabdcc]]
- [[212c30c7f8bc]]
- [[a3394b4b5d92]]
- [[aa9af05e3a90]]
- [[d20f8bf9dbc0]]

### Fixtures

- [[f99cb808a447]]
- [[17603f55e15a]]
- [[38bdafd38095]]

### Test Harness

#### `scripts/apply-br_test.sh`

- [[911d9cb1ea7d]]

## Scenarios

### Create: first run

- Expected: the mock's log holds one `br create`; receipt `was_existing=false`, `task_id=<new>`, `status=ok`. — [[cd86b48e4d76]], [[077eee9e53e2]]

### Create: re-run matches existing

- Expected: the log holds `br list --json --all --limit 0 --label spex:cafe1234:op-component-a1b2c3d4e5f6` and no `br create`; receipt `was_existing=true`, `task_id=<existing>`, `status=ok`. — [[6a31aee4a7bb]], [[cbb1d466606c]], [[d47d91d1d788]], [[776509e7042b]]

### Create: re-run matches a closed task too

- Expected: as in the previous case — no `br create`; receipt `was_existing=true`, `task_id=<existing>`, `status=ok`. — [[d2256eb89c67]], [[31e6523648b5]], [[cbb1d466606c]], [[d47d91d1d788]]

### Create: label mismatch

- Expected: the log holds one `br create`; receipt `was_existing=false`. — [[31e6523648b5]], [[cd86b48e4d76]], [[077eee9e53e2]], [[5313d9905607]]

### Create: cleanup task production

- Expected: the log holds `br list --json --all --limit 0 --label spex:E1`, then `br create --title "Code cleanup: m/X" --labels spex:E1 --type task --json --priority 3`, and no `--deps` and no `br update`; receipt `status=ok`, `was_existing=false`, `task_id=<new>`. After the run, `br show <new> --json` returns `issue_type=task`, `labels` holding exactly `spex:E1`, and no dependency. — [[363ac0db1c8d]], [[b715c6ec7149]], [[e0c372d934a7]], [[2dc674272dcc]], [[cd86b48e4d76]], [[077eee9e53e2]], [[72ef7275fa3f]]

### Create: cleanup task re-run

- Expected: no `br create`; receipt `was_existing=true`, `task_id=<existing>`, `status=ok`. — [[6a31aee4a7bb]], [[cbb1d466606c]], [[d47d91d1d788]], [[776509e7042b]]

### Close: first run

- Expected: the log holds `br show br-abc --format json`, then `br close br-abc --force --reason <op.reason>` — the `close_first_run` fixture carries a reason — and no `br update`; receipt `status=ok`. — [[7364b57e99bd]], [[474bdb843f41]], [[e125b6cbb5ff]], [[a6150e02569b]], [[291d4e87195d]]

### Close: re-run against an already-closed task

- Expected: no `br close` and no `br update`; receipt `status=ok`. — [[6abe67b0bc1f]], [[7e3c46100052]], [[d432e4d3ff3e]]

### Close: task doesn't exist

- Expected: receipt `status=error`, its error holding the failed command, with the task id, and the tracker's output. — [[2288d3ba66e3]]

### Retarget: first run

- Expected: the log holds no `br list`; it holds `br show br-open --format json`, `br update br-open --add-label spex:cafe1234:op-retarget-a1b2c3d4e5f6` and `br dep add br-open br-dep2 --type blocks`, and nothing else; receipt `status=ok`, `task_id=br-open`, no `was_existing` field. — [[1fc87effc1ea]], [[83489daf16ff]], [[0391e0078d8d]], [[f8fb9ef8024d]], [[84e087c28b33]], [[0930f7645d50]], [[85f1418e64c4]], [[087858eb431f]], [[a23ab775e7fe]]

### Retarget: re-run

- Expected: no `br dep add`; `status=ok`; the mock's state identical before and after. — [[802d74d53e9a]], [[544b5467201a]], [[41fc3d15abbc]]

### Export: a projection of the live listing

- Run `scripts/export-br.sh` with stdout captured. — [[94dde18cf39e]]
- Expected: the document validates against the task-state schema and holds exactly two entries, `{task_id, status}` for the open and the in_progress task, in the mock listing's order, with no third key. — [[c4ec7db0752b]], [[48460aec6af4]], [[ca0e186aac88]], [[9acc45548639]], [[6aeecc33180f]]

### Export: empty and deterministic

- Expected: `{"version": 1, "tasks": []}` from both. Run the export twice over an unchanged sandbox and compare the two outputs byte for byte. — [[b2e01c6e228d]], [[9acc45548639]], [[6aeecc33180f]]

### Full idempotent round-trip

- Run adapter once. Compare all 5 receipts with the case's `expected_receipts.json`. — [[108c776cb2b4]]
- Run adapter AGAIN with the same inputs. — [[776509e7042b]], [[41fc3d15abbc]]
- Expected: the second run's receipts read `status=ok` on every op, `was_existing=true` on every create; the mock's state identical before and after the second run. — [[d47d91d1d788]], [[cbb1d466606c]], [[41fc3d15abbc]], [[776509e7042b]], [[7e3c46100052]]
