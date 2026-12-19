# Reconciliation tests

## Setup

- [[08f03481470a]]
- [[e61fae88b5c3]]
- [[68503693049a]]
- [[5705df1f2ce4]]
- [[7dcc198e7017]]
- [[e6adc0dcba2d]]
- [[dc15487bdc6f]]
- [[7dcc198e7017]]
- [[c2759c136461]]
- [[2c27d88d38d7]]
- [[60b66f771e54]]
- [[8bb598723f33]]
- [[c3f96b963497]]
- [[ac83373f82d0]]
- [[e2aeb8e5c82f]]
- [[91237bd16518]]
- [[b0eb298d9c06]]
- [[8933cf678f7e]]
- [[648955fc2ed4]]
- [[f4ce53abcd09]]
- [[1eedfdf36dbf]]
- [[fc9617b21c22]]
- [[3aa41fe3de7d]]
- [[2db299131f66]]
- [[6cd9e1a6c5c7]]
- [[0aa9439afffe]]
- [[511da1ae8a40]]
- [[072cfccf0c17]]
- [[0bcd08d4cfb5]]
- [[2d4a005b68b7]]
- [[6aa7a14f4a6c]]
- [[4f0c8b15933b]]
- [[4e521035bac3]]
- [[81cee6b9654d]]
- [[d27ef54034b6]]
- [[561724b7b3f8]]
- [[da34425d1db2]]
- [[2e71f8e67028]]
- [[d88d2eab9caf]]
- [[62ef3e13465a]]
- [[922e1b90944a]]
- [[1e6ae93e676e]]
- [[d5fa348992cc]]
- [[6bd9fc2c41c4]]
- [[cc38780b5e78]]
- [[02b42d838e9c]]
- [[d65b38a73fba]]
- [[79274a77e3e1]]
- [[59fe3737b7fb]]
- [[bfbc9a8f497d]]
- [[7176bcda6da0]]
- [[f20659b779f1]]
- [[7653cf96442e]]
- [[80d4158f16a8]]
- [[8e2bbd48fb4b]]
- [[68ebb9643888]]
- [[b67a3e214b2d]]
- [[9de298034db9]]
- [[55d5870bcd16]]
- [[05718d0783b0]]
- [[e67a83b15124]]
- [[8bb360fc2b0a]]
- [[78d162c59b4a]]
- [[73eaec7151ed]]
- [[5557e0abbaf7]]
- [[a91d7c94189c]]
- [[e5d532374285]]
- [[c95e84e60e11]]
- [[93da6e26de52]]
- [[6da7b539af09]]
- [[af7b0b5f56b6]]
- [[45644069c949]]
- [[b837bfc6ab46]]
- [[3762346fc5ad]]
- [[8e8d50011f0f]]
- [[649a8a4b39bf]]
- [[c01bd32d72ff]]
- [[3dd3615c940c]]
- [[5ced0e013a02]]

### Idempotent Append

- [[e07bf8a4f7cc]]
- [[27d10a287580]]

## Scenarios

### Ok create on a node with no change event

- Expected: the [[c2674677ac57]] gains an `added` change event for node `abc123def456` with eid derived from `(cafe1234, <op_id>)` and `before` null, and a `task_created` receipt whose `for` names that eid, with `task_id: "br-new"`. — [[7b48e297f935]], [[d813ee826a37]], [[df18be29814f]], [[4ee057c5bdbd]]

### Ok create on a known node whose task is finished

- Changeset: one create op for `feedface0002` labeled `spex:<git_head>:<its op_id>`, with no dep on `br-old` and no close op. — [[305dfc13273c]]
- Expected: a `modified` change event for `feedface0002` with `before: "aaa"`, plus a `task_created` for `br-new`. — [[f327151fa676]], [[ab56812b200b]], [[8747360e6348]], [[7b48e297f935]], [[4ee057c5bdbd]]
- No `task_closed` for `br-old`, and the old pairing lines are unchanged. — [[f204eb8b8374]], [[3a60af2f0f58]], [[0e431593facf]]
- The fold answers `feedface0002 → br-new`. — [[a230e9f0bd58]]

### Ok create on a re-added node

- Expected: an `added` event with `before` null and a `task_created` for `br-2`. — [[cd2de02531dd]], [[7b48e297f935]], [[4ee057c5bdbd]]

### Ok removal close

- Expected: a `removed` change event for `feedface0001` carrying its name, node_type and module, plus a `task_closed` receipt for `br-old`. — [[7dd8bd2f4716]], [[57d817dc2694]], [[ee851b8f2976]], [[3ec87ff9f943]]
- The earlier pairing lines are unchanged. — [[3a60af2f0f58]]

### Create re-emitted with was_existing true

- Expected: nothing appended, and no error. — [[1946f405e5be]], [[52c217d46f26]], [[59ce64658966]], [[3ef8eeadc54d]], [[17f6e1d707cc]]

### Create with an error receipt

- Expected: no event, no receipt, and no error from [[2b5158af774b]]. — [[f68edb74575f]]

### Create with a skipped receipt

- Expected: nothing appended. — [[f68edb74575f]]

### Mixed ops in one batch

- Changeset: [create for known node X (its earlier task finished), create for new node Y, close br-B (removed)], in plan's ordering. — [[c598e79ed8ba]]
- Expected: the [[c2674677ac57]] gains, in op order, the modified event for X with its task_created, the added event for Y with its task_created, and the removed event for B's node with its task_closed. — [[8382bbd2e0e8]], [[7dd8bd2f4716]], [[57d817dc2694]], [[7b48e297f935]]
- The fold answers X → new task and Y → its task, with no live entry for B's node. — [[a230e9f0bd58]], [[a5bde142689d]]
- No line in the batch names X's earlier task. — [[f204eb8b8374]]

### Proposal-epic create

- Spec graph: empty, so any lookup of the stem would fail. — [[d78e2af4301a]], [[c980f5771cb1]]
- Expected: one `task_created` receipt with `for: "beef0001:2026-04-29-decouple-contract-gaps"`, no change event, and no `proposal`-keyed receipt. — [[d30a5075e663]], [[89e712d0b005]]

### Proposal-epic create without a registered event

- Expected: a structured error naming the slug and the missing referent; nothing appended. — [[0d3da43d7d08]], [[862ebe7af350]], [[6a8676257e8a]]

### Cleanup create after a removal in the [[c2674677ac57]]

- Changeset: one create op with `spec_node_kind: "cleanup"`, `spec_node_id: "abc123def456"`, `idempotency.label: "spex:E1"`. — [[e24931c095b0]]
- Expected: a `task_created` receipt with `for: "E1"` and `task_id: "br-cleanup"`, and no new change event. — [[16590fea3307]], [[5cdf10559ce8]]

### Cleanup create with no removal in the [[c2674677ac57]]

- Changeset: [cleanup create for that node's hash, labeled `spex:<git_head>:<its op_id>`] and no close op. — [[aec3d90cf6cb]], [[305dfc13273c]]
- Expected: a `removed` change event for the node with eid derived from the cleanup op's own `(git_head, op_id)`, `before: "aaa"`, `after` null and name/kind/module from the [[c2674677ac57]]'s live fold entry for the node, plus a `task_created` whose `for` names that eid. — [[92bd94665416]], [[df18be29814f]], [[3ec87ff9f943]], [[16590fea3307]], [[ee851b8f2976]]
- No `task_closed` for `br-gone`. — [[f204eb8b8374]]

### Cleanup create after a re-add

- Expected: a new `removed` event with the op's own derived eid and a `task_created` naming it, not `E1`. — [[92bd94665416]], [[df18be29814f]], [[16590fea3307]]

### Fold-back close, task live in the [[c2674677ac57]]

- Changeset: one close op, reason starting "Spec node modified", targeting `br-old`. — [[3629ce3704ba]]
- Expected: a `modified` change event for the node, its identity and prior hash from the [[c2674677ac57]]'s live fold entry for `br-old` and its current name/module/path/hash from the spec graph, plus a `task_closed` for `br-old` naming it. — [[74dc0a13f677]], [[5d37246db8a9]], [[27ddb12805eb]], [[c19e4477f6a5]]
- No `task_created`. — [[0a3e5b9d8314]]

### Fold-back close naming a task unknown to the [[c2674677ac57]]

- Expected: a structured error naming the op and the unknown task, and the [[c2674677ac57]] file byte-identical to its pre-run state. — [[b4a9f53cea62]], [[6a8676257e8a]]

### Ok retarget

- Expected: a `modified` change event for `feedface0003` with eid derived from `(cafe1234, <op_id>)` and name/kind/module from the spec graph, and a `task_retargeted` receipt whose `for` names that eid, with `task_id: "br-open"`. — [[00a8aedee016]], [[df18be29814f]], [[ba2cf485d302]], [[ee851b8f2976]], [[c19e4477f6a5]]
- No `task_closed` and no `task_created`. — [[c13516919221]]
- The fold answers `feedface0003 → br-open`, sourced from the new event. — [[224e619cd82c]]

### Retarget re-run

- The same changeset+receipts pair is reconciled again. — [[2b5158af774b]], [[59ce64658966]]
- Expected: nothing appended. — [[59ce64658966]], [[1946f405e5be]], [[52c217d46f26]], [[df18be29814f]]

### Retarget with an error receipt

- Expected: no event, no receipt, and no error from [[2b5158af774b]]. — [[f68edb74575f]]

### Absorbed entry with no ops

- Expected: one `modified` change event for `feedface0004` with eid derived from `(node, before, after)`, hashes off the entry and name/kind/module from the spec graph, and one `refresh` receipt whose `absorbed` list names exactly that eid. — [[ff762c98c906]], [[a0ab097ba606]], [[830223908dde]], [[ec05b23701ab]], [[92be788169fe]], [[ee851b8f2976]], [[c19e4477f6a5]]
- No task receipt of any kind. — [[f4a20f0e9984]]

### Absorbed entry on a partial run

- Expected: nothing for the errored create, while the absorbed entry's `modified` event and the `refresh` receipt land. — [[f68edb74575f]], [[a0ab097ba606]], [[f4a20f0e9984]], [[e518aeb9ecf1]], [[ff762c98c906]]

### Absorbed re-run

- The same changeset+receipts pair reconciled again over the [[c2674677ac57]] the prior scenario left. — [[2b5158af774b]], [[59ce64658966]]
- Expected: nothing appended and no second `refresh` receipt. — [[59ce64658966]], [[52c217d46f26]], [[a6115e6d6c14]], [[cdf9f3022191]]

### Receipt referencing nothing

- Expected: a structured error naming the op, and the [[c2674677ac57]] file byte-identical to its pre-run state. — [[6a8676257e8a]]

### Duplicate eids in the [[c2674677ac57]] and in the in-flight batch

- Expected: nothing appended for `A`, `B`'s event and receipt land once, and the colliding op appends nothing. — [[6627e3c975c0]], [[1946f405e5be]]
- The collision inside the run is what this scenario adds over a [[c2674677ac57]]-side duplicate. — [[6627e3c975c0]], [[a1a74896d8cb]]
