# Reconciliation tests

## Setup

- [[c39a1f2840ad]]
- [[20293ae14be7]]
- [[02ff22684419]]
- [[38ae9f8e3293]]

## Scenarios

### Ok create on a node with no change event

- [[c2674677ac57]] holds no change event for node `abc123def456`; the changeset has `git_head` `cafe1234` and a single create op with `spec_node_id` `abc123def456` and idempotency label `spex:cafe1234:<op_id>`; the op's receipt has `status: "ok"`, `task_id: "br-new"` and `was_existing: false`. — [[592ce726a395]], [[e2cc0f6554fc]]
- Reconcile the pair and read the appended lines: the kind and `before` of the change event, its eid against the one in the op's label, and the `for` and `task_id` of the `task_created` receipt. — [[e2cc0f6554fc]], [[fbc4c35f9959]], [[592ce726a395]]

### Ok create on a known node whose task is finished

- [[c2674677ac57]] initially holds `added` (after `aaa`) and `task_created` (task `br-old`) for node `feedface0002`. — [[0d02bb240d58]]
- The changeset has the shape that [[ca0f477fdded]] gives a modified node whose task is finished: one create op for `feedface0002`, labelled `spex:<git_head>:<its op_id>`, carrying no dep, not even on `br-old`, and accompanied by no close op; the create's receipt is ok with `task_id: "br-new"` and `was_existing: false`. — [[168789e6fa91]], [[592ce726a395]]
- Reconcile the pair, read the kind and `before` of the appended change event and the `task_id` of its receipt, search the file for a `task_closed` of `br-old`, compare the old pairing lines with their initial state, and ask the fold for the task of `feedface0002`. — [[0d02bb240d58]], [[592ce726a395]], [[8443f921a605]], [[ec31c1d9a863]], [[7a4d7d057f80]]

### Ok create on a re-added node

- [[c2674677ac57]] initially holds `added` and `task_created` (task `br-1`), then `removed` (after null) and `task_closed`, for node `feedface0005`; the changeset re-adds the node under the same name with one create op for `feedface0005`, whose receipt is ok with `task_id: "br-2"`. — [[e2cc0f6554fc]]
- Reconcile the pair and read the kind and `before` of the appended change event and the `task_id` of the appended `task_created`. — [[e2cc0f6554fc]], [[592ce726a395]]

### Ok removal close

- [[c2674677ac57]] initially holds `added` and `task_created` (task `br-old`) for node `feedface0001`; the changeset holds one close op that targets task `br-old` for a removal, with a `reason` starting with "Spec node removed"; the op's receipt has `status: "ok"`. — [[c0d68ae0c12b]]
- Reconcile the pair, read the kind, name, `node_type` and module of the appended change event and the kind and task of the appended receipt, and compare the earlier pairing lines, which remain untouched, with their initial state. — [[c0d68ae0c12b]], [[8aa67f4b13b1]]

### Create re-emitted with an existing task

- [[c2674677ac57]] initially already holds the change event and `task_created` for node `A`, task `br-7`; the changeset holds the same create op re-emitted, with the same `git_head` and the same `op_id`; its receipt has `status: "ok"`, `task_id: "br-7"` and `was_existing: true`. — [[c46d854d1cee]]
- Reconcile the pair, count the appended lines and read the returned error. — [[c46d854d1cee]]
- [[c46d854d1cee]]

### Create with an error receipt

- The changeset holds one create op, whose receipt has `status: "error"` and an empty task id, `task_id: ""`. — [[74549cc07088]]
- Reconcile the pair, look for an appended event or receipt, and read the error that [[2b5158af774b]] returns. — [[74549cc07088]], [[39a00219def0]]
- [[39a00219def0]]

### Create with a skipped receipt

- The changeset holds one create op, whose receipt has `status: "skipped"`; reconcile the pair and count the appended lines. — [[74549cc07088]]

### Mixed ops in one batch

- The changeset holds three ops in the order that [[ca0f477fdded]] gives them: a create for known node X, whose earlier task is finished, a create for new node Y, and a close of `br-B`, whose node is removed; all receipts are ok. — [[715c82aa5d4d]]
- Reconcile the pair, compare the order of the appended lines with the order of the ops, read the kind of the change event and of the receipt of each op, check that no line in the batch names X's earlier task, and ask the fold for X, for Y, which it answers with Y's task, and for the node of `br-B`, which has no live entry. — [[56dd01febaee]], [[715c82aa5d4d]], [[0d02bb240d58]], [[e2cc0f6554fc]], [[592ce726a395]], [[c0d68ae0c12b]], [[8443f921a605]], [[7a4d7d057f80]]

### Epic create with a registered event

- [[c2674677ac57]] initially holds a `registered` event for the proposal, with `eid: "beef0001:2026-04-29-decouple-contract-gaps"`, and the spec graph is empty. — [[ab4aa4a7bd20]], [[a83aa3ce2dcf]]
- The changeset holds one create op with `spec_node_kind: "proposal_epic"`, the proposal stem as `spec_node_id: "2026-04-29-decouple-contract-gaps"`, and the registered eid in `idempotency.label: "spex:beef0001:2026-04-29-decouple-contract-gaps"`; its receipt has `status: "ok"`, `task_id: "br-epic"` and `was_existing: false`. — [[a836c37ded05]]
- Reconcile the pair, read the `for` of the appended `task_created`, and look for an appended change event, for a receipt keyed by `proposal` and for a failed lookup in the spec graph. — [[ab4aa4a7bd20]], [[82f3ff0e5444]], [[a83aa3ce2dcf]]

### Epic create without a registered event

- The changeset is the one of the epic scenario above, and [[c2674677ac57]] holds no `registered` event for the slug. — [[56d05c7c6d2d]]
- Reconcile the pair, read the returned error and count the appended lines. — [[56d05c7c6d2d]], [[ac7c17d04bac]], [[62b89f81a6fd]]
- [[ac7c17d04bac]]

### Cleanup create after an earlier removal

- In the initial [[c2674677ac57]] the latest change event of node `abc123def456` is a `removed` event with eid `E1`, from a prior run whose cleanup errored. — [[9c47c761ab2a]]
- The changeset holds one create op with `spec_node_kind: "cleanup"`, `spec_node_id: "abc123def456"` and `idempotency.label: "spex:E1"`, which carries the removal event's own eid; its receipt has `status: "ok"`, `task_id: "br-cleanup"` and `was_existing: false`. — [[9c47c761ab2a]]
- Reconcile the pair, read the `for` and `task_id` of the appended `task_created`, and look for an appended change event. — [[9c47c761ab2a]]

### Cleanup create that mints the removal

- [[c2674677ac57]] initially holds `added` (after `aaa`) and `task_created` (task `br-gone`) for the node being cleaned up, and no `removed` event for it. — [[388f496db4d5]]
- The changeset holds only a cleanup create for that node's hash, labelled `spex:<git_head>:<its op_id>`, and no close op; the receipt is ok with `task_id: "br-cleanup"`. — [[388f496db4d5]]
- Reconcile the pair, count the appended lines, read the kind, eid, `before`, `after`, name, kind of node and module of the appended change event and the `for` of the appended `task_created`, and search the file for a `task_closed` of `br-gone`. — [[388f496db4d5]], [[9c47c761ab2a]], [[fbc4c35f9959]], [[8aa67f4b13b1]], [[8443f921a605]]

### Cleanup create after a re-add

- [[c2674677ac57]] initially holds `removed` (eid `E1`) for the node, then `added` and `task_created` for the same hash: the node was re-added, then finished; the changeset holds a cleanup create labelled `spex:<git_head>:<its op_id>`. — [[388f496db4d5]]
- Reconcile the pair, read the kind and eid of the appended change event, and compare the `for` of the appended `task_created` with that eid and with `E1`. — [[388f496db4d5]], [[fbc4c35f9959]]

### Fold-back close of a live task

- [[c2674677ac57]] initially holds `added` and `task_created` (task `br-old`) for a `test_section` node; the changeset holds one close op that targets `br-old`, with a reason starting "Spec node modified"; the close op's receipt has `status: "ok"`. — [[d1cc8aeed660]], [[50e9d9ccf60a]]
- Reconcile the pair, compare the identity and prior hash of the appended change event with the live fold entry for `br-old` and its current name, module, path and hash with the spec graph, read which task and which event the appended `task_closed` names, and look for a `task_created`. — [[50e9d9ccf60a]], [[5824acc4671e]], [[4017605af372]]

### Fold-back close of an unknown task

- The changeset holds one close op with a reason starting "Spec node modified" that targets a task with no fold entry at all in [[c2674677ac57]]; the close op's receipt has `status: "ok"`. — [[30abac6de3dd]]
- Reconcile the pair, read the returned error, and compare the file of [[c2674677ac57]] byte for byte with its state before the run. — [[30abac6de3dd]], [[a1a43c28fe74]], [[62b89f81a6fd]]
- [[30abac6de3dd]]
- [[a1a43c28fe74]]

### Ok retarget

- [[c2674677ac57]] initially holds `added` and `task_created` (task `br-open`) for node `feedface0003`; the changeset holds one retarget op that targets `br-open`, with `spec_node_id: "feedface0003"`, that node's new content hash and `labels: ["spex:cafe1234:<op_id>"]`; the op's receipt has `status: "ok"` and `task_id: "br-open"`. — [[25905bdd12ae]], [[0118a4c352ed]]
- Reconcile the pair, compare the eid of the appended change event with the one in the op's label and its name, kind and module with the spec graph, read the `for` and `task_id` of the appended `task_retargeted`, look for a `task_closed` or `task_created`, and ask the fold for the task of `feedface0003` and for its sourcing event. — [[25905bdd12ae]], [[fbc4c35f9959]], [[8aa67f4b13b1]], [[0118a4c352ed]], [[6e0689570a45]]

### Retarget with an error receipt

- The changeset is the same retarget changeset, and its receipt has `status: "error"`; reconcile the pair, look for an appended event or receipt, and read the error that [[2b5158af774b]] returns. — [[74549cc07088]], [[39a00219def0]]

### Absorbed entry with no ops

- The changeset has empty `ops` and one `absorbed` entry, with node `feedface0004`, before `aaa`, after `bbb` and reason "typo sweep"; the receipts have empty `ops` and status complete. — [[5572b8d56dff]]
- Reconcile the pair, read the kind and eid of the appended change event, compare its hashes with the entry and its name, kind and module with the spec graph, read the `absorbed` list of the appended `refresh` receipt, and look for a task receipt of any kind. — [[5572b8d56dff]], [[b1bc0f07e4f2]], [[8aa67f4b13b1]], [[7ec58c8febe6]], [[d3134d8f4f72]]

### Absorbed entry on a partial run

- The changeset holds one create op plus one `absorbed` entry; the receipts carry the create with `status: "error"`, and their top-level status is partial. — [[881a8e00d0dd]]
- Reconcile the pair, and look for lines of the create, for the change event of the absorbed entry and for the `refresh` receipt. — [[74549cc07088]], [[881a8e00d0dd]], [[7ec58c8febe6]]

### Absorbed re-run

- Reconcile the same pair of changeset and receipts again over the [[c2674677ac57]] that the prior scenario left behind, count the appended lines and count the `refresh` receipts. — [[741f52f95499]]

### Duplicate eids on disk and in the batch

- [[c2674677ac57]] initially holds the change event and `task_created` for node `A`, which makes the duplicate on its side; the changeset holds three creates in this order: the same create op for `A` re-emitted, with the same `git_head` and the same `op_id`, a create op for node `B`, and a second create op whose derived eid collides with that of `B`; the receipts are all ok. — [[4a11dc1adfc6]]
- Reconcile the pair and count the lines appended for `A`, for `B` and for the colliding op; the decomposition could plausibly get wrong whether the eid predicate answers for both sources. — [[a70bd19cc8e0]], [[4a11dc1adfc6]]
