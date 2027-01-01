# Consistency invariants

## Setup

- [[61039b8d98ec]]
- [[63a436e28ca0]]
- [[5a97896259b8]]
- [[c48420a00f19]]

### Fixtures

- [[8c2cecbf8caf]]
- [[20288766dc18]]
- [[91d9b9754a33]]

### The five invariants

- [[9bccb3d4325b]]
- [[25905bdd12ae]]
- [[7ec58c8febe6]]
- [[bd37164d1e26]]
- [[47f12946e259]]
- [[689a4dc05ea0]]
- [[f41a401d676d]]

## Scenarios

### Happy path

- Make a full complete run with 5 ok creates and 2 ok closes: 2 of the creates are for nodes whose earlier tasks are finished, 1 is a cleanup, and the closes are a removal and a fold-back. — [[592ce726a395]], [[9c47c761ab2a]], [[c0d68ae0c12b]], [[50e9d9ccf60a]]
- Check all the invariants over this run, which is to run clean: all of them pass, and [[c2674677ac57]] gains exactly the expected events and receipts. — [[9bccb3d4325b]], [[bd37164d1e26]], [[47f12946e259]], [[689a4dc05ea0]], [[f41a401d676d]]
- Read [[c2674677ac57]] and the snapshot at the locations that [[a9aa93774cc2]] answered for the fixture project, compare both with their content before the clean complete run, and check that both are schema-valid. — [[655e7aa653f0]], [[5196f7a1bbbd]], [[689a4dc05ea0]], [[f41a401d676d]]

### Invariant 1: an ok create with no referent

- [[57e73107715d]]
- As a negative test via an injected bug, run a pair of changeset and receipts constructed so that an ok create op has no referent; read the returned error, and compare the file of [[c2674677ac57]] byte for byte with its state before the run. — [[9bccb3d4325b]], [[57e73107715d]], [[bd37164d1e26]], [[62b89f81a6fd]]

### Invariant 1: a double pairing

- [[b712d194f5d8]]
- Run a batch where two `task_created` receipts would pair with the same change event; read the error and [[c2674677ac57]]. — [[b712d194f5d8]], [[62b89f81a6fd]]

### Invariant 1: a retarget pairing

- Run an ok retarget pair of changeset and receipts over the temporary `.spex/` to completion and validate both appended lines against [[65013bcc73e6]]; then reconcile the same pair again over the [[c2674677ac57]] that already holds them and count the appended lines. — [[25905bdd12ae]], [[47f12946e259]], [[f41a401d676d]], [[a70bd19cc8e0]]

### Invariant 1: an absorbed batch

- Run a batch with two absorbed entries to completion, read every line that the run appended, and check that nothing lands besides what the cited units name. — [[7ec58c8febe6]], [[5572b8d56dff]], [[d3134d8f4f72]]
- Then construct a variant of the batch whose `refresh` receipt names an eid that no absorbed event carries, run it, and read the error and [[c2674677ac57]]. — [[bd37164d1e26]], [[62b89f81a6fd]]

### Invariant 1: a cleanup's self-minted removal

- Run to completion a cleanup create op for a node whose [[c2674677ac57]] holds no prior `removed` event, then re-run its pair of changeset and receipts and compare [[c2674677ac57]] before and after the re-run. — [[388f496db4d5]], [[9c47c761ab2a]], [[47f12946e259]], [[fbc4c35f9959]]

### Invariant 2: a dangling receipt reference

- Run a batch with a receipt whose `for` names an eid absent from both the existing [[c2674677ac57]] and the batch being appended, and then a variant of an ok retarget batch in which the receipt with such a `for` is the `task_retargeted` one; read the error and [[c2674677ac57]] after each. — [[bd37164d1e26]], [[62b89f81a6fd]]

### Invariant 3: a re-run

- Run a complete reconcile and capture byte-for-byte the [[c2674677ac57]] that it left behind, then run the identical pair of changeset and receipts again; read what the second run reports, and compare [[c2674677ac57]] with the capture by content equality, not just by line count. — [[47f12946e259]], [[a70bd19cc8e0]]

### Invariant 4: partial status

- Run with a receipts document whose top-level status is `partial`; compare the snapshot on disk with its pre-run baseline by content equality, and look in [[c2674677ac57]] for the events of the ok ops. — [[689a4dc05ea0]], [[5196f7a1bbbd]], [[231e68d5ca92]], [[8780aad351ee]]

### Invariant 4: complete status

- Run with a receipts document whose top-level status is `complete`, and read the snapshot on disk. — [[689a4dc05ea0]]

### One snapshot format across both writers

- From a fixture spec tree, a fixed timestamp and two destinations, produce one file by the atomic write of [[f85bd2f94aeb]] and the other by the `merkle` module's own in-place `Save`, and compare the two files byte by byte, so that a second implementation of the snapshot format fails loudly instead of silently. The timestamp is fixed because `created_at` is the only field that would otherwise differ between two writes. — [[4f79b663354b]], [[670d4e9ca5e5]]

### Invariant 5: a schema-invalid line

- Run a batch that would append a change event missing its `node` field; read the error and the [[c2674677ac57]] on disk. — [[f41a401d676d]], [[553cd23b56a1]], [[62b89f81a6fd]]

### Invariant 5: an undeclared node type

- Run a batch that would append a change event whose `node_type` is `endpoint`, a line that passes [[65013bcc73e6]], while the resolved profile is the default, which declares no such type; read the error and [[c2674677ac57]]. — [[1f146550588a]], [[62b89f81a6fd]]
- Rerun the batch under a profile that declares `endpoint`, and look for the line in [[c2674677ac57]]. — [[1f146550588a]]

### Lineage of a node's tasks

- [[16819aaf54ae]]
- [[fd36b9fcd9f8]]
- [[7a4d7d057f80]]
- Over a [[c2674677ac57]] that holds an earlier `task_created` for a node whose task is finished, run to completion a changeset that carries a plain create for that node, with no close beside it. — [[ec31c1d9a863]], [[16819aaf54ae]]
- Look in [[c2674677ac57]] for the earlier `task_created`, for a `task_closed` after it and for the new pairing, and ask the fold for the node's task; the assertion on the presence of the old line, unclosed, is the test itself. — [[ec31c1d9a863]], [[8443f921a605]], [[7a4d7d057f80]]
