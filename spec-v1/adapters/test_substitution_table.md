# Substitution table tests

## Setup

- [[3f6ac0ad2a2e]]

### Fixtures

- [[041487033970]]
- [[0a3516d9c286]]

## Scenarios

### Linear chain: A → B → C

- [[70952a6880c3]]
- Run the `linear_chain` changeset against the mock `br`, whose simulated creates produce the task ids A=`br-100`, B=`br-101`, C=`br-102`. — [[70952a6880c3]], [[14037a966d09]]
- Compare the `br` invocations with `br create ...` with no deps flag for A, `br create ... --deps blocked-by:br-100` for B, resolved from `op-component-a1b2c3d4e5f6`, and `br create ... --deps blocked-by:br-101` for C, resolved from `op-component-b2c3d4e5f6a1`. — [[bd78a00ee32d]], [[1654124454e4]]

### Parent ref:op

- Run the `parent_ref` changeset against the mock `br`: `op-proposal_epic-2026-04-18-decouple-spex-from-br` creates a proposal epic, simulated to produce task `br-50`, and `op-component-a1b2c3d4e5f6` creates a component whose parent is `{ref:op,op_id:op-proposal_epic-2026-04-18-decouple-spex-from-br}`; compare the parent flag of the component's `br create` with `--parent br-50`. — [[bd78a00ee32d]], [[2aeb7ceb3818]]

### Mixed refs in the deps of one op

- Run an op whose deps are `[{ref:op,op_id:op-component-c3d4e5f6a1b2}, {ref:task,task_id:br-77}]`, with `op-component-c3d4e5f6a1b2` simulated to resolve to `br-200`; compare the invocation with `br create ... --deps blocked-by:br-200 --deps blocked-by:br-77`. — [[92c870aba627]], [[bd78a00ee32d]], [[1654124454e4]]

### Ref to an errored op

- Run `op-component-e5f6a1b2c3d4`, which depends on `op-component-d4e5f6a1b2c3` by `ref:op`, with `op-component-d4e5f6a1b2c3` errored; read the status and the error message in its receipt, and look in the invocation log for calls made for it. — [[913a153e9df1]], [[795c70e6d79f]], [[5131f38781f7]]

### Ref to an idempotent re-match

- Run `op-component-e5f6a1b2c3d4`, which depends on `op-component-c3d4e5f6a1b2`, a create whose label matched an existing task and which is receipted `ok` with `was_existing=true` and `task_id=br-10`; compare the task id that the deps of `op-component-e5f6a1b2c3d4` resolve to with `br-10`, and look whether execution proceeds normally. — [[14037a966d09]], [[bd78a00ee32d]]

### Forward ref before the table has an entry

- Take a programmer error, a malformed changeset in which `op-component-b2c3d4e5f6a1` references `op-component-a1b2c3d4e5f6`, which has not been executed yet or does not exist; compare the error at `op-component-b2c3d4e5f6a1` with `dep ref: dependency op-component-a1b2c3d4e5f6 not yet resolved`. — [[913a153e9df1]]
- [[737864a33975]]

### A v3 ref shape

- [[060081db23cb]]
- Run `op-component-b2c3d4e5f6a1` with a dep written in the v3 task-ref spelling, the retired discriminator and its id key, as `scripts/testdata/substitution/legacy_ref/changeset.json` fixes them; read the status and the reason in its receipt, and look in the invocation log for calls made for it: nothing is executed against `br` for this op. — [[795c70e6d79f]], [[5131f38781f7]], [[060081db23cb]]
