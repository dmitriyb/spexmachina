# Ingest command tests

## Setup

- [[581d1ff744c4]]
- [[466ab0e3c43a]]
- [[4ef2b13aa01e]]
- [[e78c53ec2d90]]
- [[fe89fe23feff]]
- [[2805c106a552]]
- [[bc6d3a80908e]]
- [[0a0b88cbcc5a]]
- [[3dd551af7fc0]]
- [[6cb0752e1095]]
- [[6eadcedcb33a]]
- [[0d333aecbe7c]]
- [[6d81b5382dca]]
- [[46cbd9e8ed70]]
- [[0c9843d053e6]]

## Scenarios

### Happy path: complete run

- `spex ingest --changeset changeset.json --receipts receipts.json` — [[3589714e50f8]]
- Expected: exit 0; the [[c2674677ac57]] gains the batch's change events and receipts; the snapshot rewritten; stdout is a JSON summary with the counts, `snapshot_saved` true and status `complete`. — [[226682ee8b74]], [[a39075f43cbb]], [[39abe154c0b7]], [[e061ad32d440]]

### Partial run

- `spex ingest --changeset partial/changeset.json --receipts partial/receipts.json` — [[3589714e50f8]]
- Expected: exit 0; stdout summary has `snapshot_saved: false`; snapshot file unchanged on disk; the ok ops' lines appended, ahead of the snapshot. — [[39abe154c0b7]], [[5c88d83c1157]], [[f68edb74575f]], [[a02cfd2f8942]]

### Missing --changeset flag

- `spex ingest --receipts x.json` — [[3589714e50f8]], [[11ebf7de15a4]]
- Expected: exit 1; stderr names the missing `--changeset` flag. — [[11ebf7de15a4]]

### Missing --receipts flag

- Expected: exit 1; stderr names the missing `--receipts` flag. — [[dc56dc7262bc]]

### Mismatched op_id references

- Expected: exit 1; error `"ingest: receipt op_id <id> not in changeset"`. — [[644c1d418de3]], [[6a8676257e8a]]

### Missing op receipt

- Expected: exit 1; error `"ingest: no receipt for op <id>"`. — [[3753f2d25b28]], [[6a8676257e8a]]

### Schema violation in `receipts.json`

- Expected: exit 1; a decoder error giving its location. — [[049dcc271f89]]

### Invariant failure

- Expected: exit 2; stderr names the invariant and the offending op; the [[c2674677ac57]] on disk unchanged. — [[6e378f291594]], [[6ba82b8b032f]], [[9968becb3916]], [[6a8676257e8a]]

### Re-run idempotency

- Run ingest; run ingest again with the same inputs. — [[3589714e50f8]], [[59ce64658966]]
- Expected: the second run exits 0 with the same `ok`, `skipped` and `errors` counts and `events_appended` and `receipts_appended` at 0; the [[c2674677ac57]] and the snapshot byte-identical after it. — [[17f6e1d707cc]], [[a39075f43cbb]], [[59ce64658966]]

### Pre-flight refusal in both modes

- With no `.spex/` at the resolved location: the not-a-spex-project exit, stderr naming `spex init`; neither pathway runs. — [[d18d28b2a010]]
- With a [[c2674677ac57]] line that violates the [[65013bcc73e6]]: the same code in normal and refresh mode alike, stderr names `spex doctor`, the [[c2674677ac57]] untouched: the check runs before `--mode` forks, so neither mode's own reader is reached. — [[b55be7976ecf]], [[9df7fb439ba8]]

### A v3 pair is refused at the version envelope

- `spex ingest --changeset <v3.json> --receipts <v1.json>` — [[3589714e50f8]], [[60b66f771e54]]
- Expected: exit 1 from the command's pre-flight naming the version, before either mode runs; nothing appended, snapshot untouched. The pre-flight requires `version: 4` on the changeset and `version: 2` on the receipts. — [[5136ebb07b94]], [[60b66f771e54]], [[6a8676257e8a]]

### Unknown --mode value

- `spex ingest --changeset <valid.json> --receipts <valid.json> --mode bogus`. — [[3589714e50f8]], [[083b884be4c1]]
- Expected: exit 1; stderr is `ingest: --mode must be normal or refresh, got "bogus"`. The mode check runs after both artifacts load, so unreadable paths surface their own error first. — [[083b884be4c1]], [[cdf439788c89]]
