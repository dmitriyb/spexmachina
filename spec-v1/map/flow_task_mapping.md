# Task creation mapping flow

## Data Shapes

- [[a4852b3afc39]]

## Steps

### Data Flow

- Writers: no task-creating command; ingest and the Registrar, through the one append primitive. — [[20445e4cfbe6]], [[3e129fb164ae]]
- Readers: [[205e67ca4aad]] answers every read; skills read through [[08909d62930b]], a read-only face. — [[9b93392997d0]], [[97fb5d40f2fe]], [[039ddd78605f]]
- Tracker input: the task-state artifact; liveness is read fresh. — [[4b0bdc0566f5]], [[ad3888809957]]
- Event identity: plan derives the eid from `git_head` and `op_id`, as ingest does, and labels the create op; a retarget op carries a plain label. — [[4c01b35883df]], [[0ce4f5c87048]], [[ebd1703d903e]], [[e8ab6a992598]], [[9e5cb047189b]], [[508baf5fd28e]]

### Lifecycle

#### Create (new spec node)

- Plan: derives the eid and labels the create op. — [[4c01b35883df]], [[e8ab6a992598]]
- Adapter: runs `br create`, applying the label at create time. — [[3a50771e4aab]], [[04b1dcdc7205]]
- Ingest: appends the `added` event and its `task_created` receipt. — [[81bd30fb9759]]
- Baselining: the snapshot is saved only on complete receipts. — [[eb92728f403a]]
- [[2487421b5336]]
- [[d573ba285f3d]]

#### Retarget (modified spec node, task still open)

- Plan: classifies a retarget; the op carries the event's label, in `labels`. — [[579d2deb0a48]], [[9e5cb047189b]], [[508baf5fd28e]]
- Adapter: runs `br update`; no probe. — [[c1d5343a2bcb]], [[aed266135c39]]
- Ingest: appends the `modified` event and its `task_retargeted` receipt; nothing else. — [[88fa7572df47]], [[6fa5aa5c77c6]]
- Fold and bracket: the retarget is task-bearing; the bracket widens. — [[d46dc4d24431]], [[b1974fa76a7b]]
- [[8c750acb4c14]]

#### Successor (modified spec node, task finished)

- Plan: a plain create; no close. — [[c22b45eeb4c4]], [[8932bbe450f6]]
- Plan: a fresh label, from this run's `git_head` and op; no lookup, no cursor. — [[e8ab6a992598]], [[0ce4f5c87048]], [[4c01b35883df]], [[541fa044b142]]
- Adapter: creates the task as for a new node. — [[c22b45eeb4c4]]
- Ingest: appends the `modified` event and a `task_created` receipt; the old pairing stays as lineage, unclosed. — [[81bd30fb9759]], [[810261adc7c2]], [[1cfab332a6ee]]
- [[7c8ed53c5414]]
- [[859b049343c3]]

#### Delete (removed spec node, task still open)

- Plan: classifies a close, with its reason. — [[923bd13a33f4]], [[4c92d70f8c99]]
- Adapter: closes the task. — [[1a174a3bfbf8]]
- Ingest: appends the `removed` event and the `task_closed` receipt; the biography survives. — [[81bd30fb9759]], [[9d906d071051]]
- [[d71016da238f]]

#### Cleanup (removed spec node, task finished)

- [[27db48e05d3d]]
- [[84d501db6e42]]
- [[945a4c6c46b2]]
- [[a1f4c8341a7e]]
- [[b74956e57960]]
- [[edc864f92377]]

#### Absorb (marked cosmetic modification)

- [[22a31e16d102]]
- [[56aafc40e084]]
- [[a9f5504d3209]]
- [[c0121c57f99b]]

#### Proposal epics

- [[7dcf095435d9]]
- [[7e26848d01c5]]
- [[7beaba2b7a4c]]
- [[574d085ca59c]]
- [[6c07e86267fc]]
- [[0df733b30388]]
- [[83b7876e9b25]]

### Invariants

- [[545899b43a9c]]
- Create pairings: cleanup, epic. — [[945a4c6c46b2]], [[574d085ca59c]]
- Retarget pairing: its own `modified` event. — [[88fa7572df47]]
- [[3befee1fac02]]
- [[83b7876e9b25]]
- [[ebd1703d903e]]
- [[eb92728f403a]]
- [[ce6272783160]]
- [[6105b9c2e377]]
- [[c4fa6ebacd79]]

### Task-state artifact

- `version`: its value. — [[bd00144cb1d0]]
- `tasks[].task_id`: the tracker's id, the artifact's key. — [[4d63aa5349a2]], [[7ebab2a6caac]]
- `tasks[].status`: its values; nothing else. See `spec/schema/arch_task_state_schema.md`. — [[d8a0cad4bebb]], [[2b784f1a7e69]]

### Changeset op

- `idempotency.label`: on creates, one rule, the only channel; `labels` on retargets. — [[e8ab6a992598]], [[1a470d69e62f]], [[ed5d8daf5540]], [[508baf5fd28e]]
- `spec_node_kind`: its values; what ingest branches on. — [[d2cbdf21aa6a]], [[3d84353d1854]]
- `spec_node_id`: its shape. — [[6fb3c5d7cd09]]

### Receipt entry

- `op_id`: the eid's derivation. — [[0ce4f5c87048]]
- `status`: its values; what appends. — [[dae1672ece2a]], [[f5ff2b5f7d34]]
- `task_id`: the tracker's id. — [[4d63aa5349a2]]
- `was_existing`: its meaning; retargets. — [[2487421b5336]], [[1d324676c712]]

### Line shapes

- Change event: its fields, optional `path`. — [[358df83dc9fd]], [[a8ab17e51c1c]]
- Registered event: what it records, its eid. — [[c2f7e37b13d8]], [[7beaba2b7a4c]]
- Task receipt: `for`; a legacy slug. — [[b7004628708e]], [[0df733b30388]]
- Refresh receipt: `absorbed`. — [[f68d6a8fe601]]
- [[b1ea4c13e475]]
