# Ingest command tests

## Setup

- [[2d53b2a1ef16]]
- [[899143bedf69]]

## Scenarios

### Complete run

- On a complete pair of changeset and receipts, run `spex ingest --changeset changeset.json --receipts receipts.json`; read the exit status, [[c2674677ac57]] and the snapshot. — [[6f3d5670f939]], [[2f71472d41a4]], [[689a4dc05ea0]]
- Compare stdout of the same run with the form `{"ok": N, "skipped": M, "errors": 0, "events_appended": …, "receipts_appended": …, "snapshot_saved": true, "status": "complete"}`. — [[3e4dd682fc2f]], [[224995e0ade4]], [[96d33ca74f80]]

### Partial run

- With a snapshot present beside the partial-status pair, run `spex ingest --changeset partial/changeset.json --receipts partial/receipts.json`; read the exit status and [[c2674677ac57]], compare the snapshot file on disk with its earlier bytes, and read `snapshot_saved` in the stdout summary. — [[6f3d5670f939]], [[689a4dc05ea0]], [[5196f7a1bbbd]], [[8780aad351ee]], [[96d33ca74f80]]

### Missing --changeset flag

- In a `t.TempDir()` project that holds the receipts file `x.json`, with no `--changeset` value on the command line, run `spex ingest --receipts x.json`; read the exit status and stderr. — [[1c3cf4f1c47d]], [[74b89c537dfa]]

### Missing --receipts flag

- In the same `t.TempDir()` project, now holding a changeset file and with no `--receipts` value on the command line, run the command with the changeset only; read the exit status and stderr. — [[1c3cf4f1c47d]], [[74b89c537dfa]]

### Mismatched op id

- Run the command on a receipts document that references an `op_id` not in the changeset; read the exit status and the error. — [[f3a8ab55d5c1]], [[1c3cf4f1c47d]], [[475eaa553963]]

### Missing op receipt

- Run the command on a changeset with 5 ops and a receipts document that holds only 4 op entries, one missing; read the exit status and the error. — [[f3a8ab55d5c1]], [[1c3cf4f1c47d]], [[475eaa553963]]

### Schema violation in the receipts

- Run the command on a `receipts.json` that is malformed JSON or misses a required field; read the exit status and the error. — [[1c3cf4f1c47d]]

### Invariant failure

- Run the command on a deliberately crafted pair of changeset and receipts whose ok create has no referent; read the exit status and stderr, and compare [[c2674677ac57]] on disk with its earlier bytes. — [[57e73107715d]], [[d62023c3ee97]], [[d69a2c805792]], [[62b89f81a6fd]]

### Re-run

- Run ingest, then run it again with the same inputs; read the second exit status, compare `ok`, `skipped` and `errors` of the two summaries, read `events_appended` and `receipts_appended` of the second, and compare [[c2674677ac57]] byte for byte, and the snapshot with its `created_at` left out, before and after the second run. — [[47f12946e259]], [[6f3d5670f939]]

### Pre-flight refusal in both modes

- Run the command at a resolved location with no project state; read the exit status and stderr against the refusal that [[a9aa93774cc2]] gives a directory that was never initialised. — [[d777a58f3830]]
- On a project whose [[c2674677ac57]] carries a line that violates [[65013bcc73e6]], run the command in normal mode and in refresh mode; read the exit status and stderr of each, and compare [[c2674677ac57]] with its earlier bytes. — [[a762d4d5be09]]

### A v3 pair

- Run `spex ingest --changeset <v3.json> --receipts <v1.json>`, where the changeset carries `"version": 3` with a dep in the v3 task-ref spelling and the receipts carry `"version": 1`; read the exit status and the error, and compare [[c2674677ac57]] and the snapshot with their earlier bytes: nothing is appended, and the snapshot is untouched. — [[db6810f34169]], [[1c3cf4f1c47d]]

### Unknown --mode value

- With a valid changeset and a valid receipts file in the `t.TempDir()` project, run `spex ingest --changeset <valid.json> --receipts <valid.json> --mode bogus`; read the exit status and stderr. — [[1c3cf4f1c47d]], [[66e970a4d41b]]
