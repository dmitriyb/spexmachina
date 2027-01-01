# Idempotency tests

## Setup

- [[1304c409b898]]
- [[12551060ca40]]
- [[5b03747f420e]]
- [[b25100e0954c]]
- [[959a09a7071c]]

### Fixtures

- [[62b26287fd6d]]
- [[431f818a363f]]

### Test harness

- [[48c9e92830a5]]
- [[b8de94be4c07]]

## Scenarios

### Create: first run

- Run a changeset with one create op whose `idempotency.label` is `spex:cafe1234:op-component-a1b2c3d4e5f6` against an empty `br` sandbox; read the invocation log and the receipt. — [[d31d5908d5bf]], [[720d31b70c62]]

### Create: re-run with an existing task

- Run the same changeset with the same label `spex:cafe1234:op-component-a1b2c3d4e5f6` against a `br` sandbox holding a task that carries that label from a prior run; read the probe and the calls after it in the invocation log, and the receipt. — [[d20b8301032b]], [[6eff973dff12]]

### Create: re-run with a closed task

- Run the same changeset with the same label against a sandbox whose task carrying `spex:cafe1234:op-component-a1b2c3d4e5f6` is closed in the tracker; read the invocation log and the receipt. — [[d20b8301032b]], [[6eff973dff12]]

### Create: label mismatch

- Run a changeset with the label `spex:<eid-A>` against a sandbox holding a task with the label `spex:<eid-B>`, a different event's eid, the case of a finished predecessor of the same node included; read the invocation log and the receipt. — [[d20b8301032b]], [[d31d5908d5bf]]

### Create: cleanup task production

- Run a changeset create op with `spec_node_kind: "cleanup"`, `idempotency.label: "spex:E1"`, `title: "Code cleanup: m/X"`, no `labels` key, no `deps` and `priority: 3` against an empty `br` sandbox, and read the receipt. — [[d31d5908d5bf]]
- Compare the invocation log with the check `br list --json --all --limit 0 --label spex:E1`, which finds nothing here, followed by `br create --title "Code cleanup: m/X" --labels spex:E1 --type task --json --priority 3`, with no `--deps` flag at all, and look in the log for a `br update`. — [[d20b8301032b]], [[720d31b70c62]], [[a3fa628b0dd8]], [[1654124454e4]], [[9d5b978f5eab]]
- After the run, compare the output of `br show <new> --json` with `issue_type=task`, with `labels` that contains exactly `spex:E1`, and with no dependency. — [[a3fa628b0dd8]], [[720d31b70c62]]

### Create: cleanup task re-run

- Run the same cleanup changeset against a sandbox already holding a task with the label `spex:E1` from a prior run; read the probe `br list --json --all --limit 0 --label spex:E1` and the calls after it in the invocation log, and the receipt. — [[d20b8301032b]], [[6eff973dff12]]

### Close: first run

- Run the `close_first_run` fixture, a changeset close op that targets task `br-abc`, carries a reason and has no `labels` key, while `br-abc` exists and is open; read the invocation log and the receipt. — [[a6c09d07cfb7]], [[bbd08337feb3]], [[b9a4c5b3215b]]

### Close: re-run with an already-closed task

- Run a changeset close op that targets task `br-abc` after an earlier run of this changeset closed `br-abc` in the tracker; read the invocation log and the receipt. — [[1bc055445f43]], [[b9a4c5b3215b]]

### Close: missing task

- Run a changeset close op that targets `br-xyz` against a tracker with no such task; read the receipt and its error message. — [[954d4177a77f]], [[795c70e6d79f]]

### Retarget: first run

- Run a changeset retarget op that targets task `br-open` with `labels: ["spex:cafe1234:op-retarget-a1b2c3d4e5f6"]` and two deps, which resolve to `br-dep1`, which `br-open` already carries, and `br-dep2`, which it does not; read the whole invocation log in order, and the receipt. — [[6f2377ce9a28]], [[11ecf1bc091c]], [[9d5b978f5eab]], [[148c519fd6b8]], [[cff8226290d5]]

### Retarget: re-run

- Run the same changeset again, with `br-open` now carrying the event label and both deps; read the invocation log and the receipt, and compare the tracker state before and after. — [[129ad78a4266]], [[cff8226290d5]]

### Export: projection of the live listing

- Run `scripts/export-br.sh` with stdout captured against a sandbox holding three tasks, one open, one in_progress and one closed; validate the document against the task-state schema, and compare its entries, their keys and their order with what `br list` returned. — [[54eb069e9b8e]], [[68f303eecc6f]], [[ed5eaab04853]], [[0d53d675c93b]], [[715097fc6e1a]]

### Export: empty and deterministic

- [[e0a635c5e1f6]]
- Run the export against a sandbox holding only closed tasks, and separately against an empty sandbox; read the exit status and the document of each. — [[8436e3d5993f]]
- Run the export twice over an unchanged sandbox and compare the two outputs byte for byte. — [[e0a635c5e1f6]]

### Full idempotent round-trip

- Run the adapter once on a changeset with 3 creates, 2 new and 1 matching an existing task, and 2 closes, 1 of an open task and 1 of an already closed one; compare all 5 receipts with the expected ones. — [[d31d5908d5bf]], [[6eff973dff12]], [[bbd08337feb3]], [[1bc055445f43]]
- Run the adapter again with the same inputs; read the `status` of every op, `was_existing` of every create and the calls made for every close, and compare the tracker state before and after this second run. — [[6eff973dff12]], [[1bc055445f43]]
