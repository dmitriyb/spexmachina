# spexbaseline

The baseline pair for format v1: the lifecycle and adapters modules written as owned, ordered units.

- The run succeeded.
- The run found a defect.

## Requirements

### Functional

- FR1: Recorded work — Every task change is recorded and applied through receipts.

## Module: lifecycle

The task lifecycle.

- A task whose receipt records success.

### Requirements

- FR1: Journal of changes — Task changes are journaled.
  - Every task change is recorded as one history line.

### Architecture

#### Journal

##### Responsibilities

- The history is append only and never rewritten.
- The history is append only and never rewritten here.
- A reader replays the history from its first line.
  - The history is append only and never rewritten.

##### Interface

```json
{"event": "created"}
```

## Module: adapters

Adapters that apply a changeset.

### Requirements

- FR1: Receipts — An adapter writes one receipt per task.
  - An adapter applies a changeset and writes one receipt per task.

### Architecture

#### Writer

##### Responsibilities

- Each receipt names the task it settles.
- A failed apply exits with exit 1.
- Replay needs a stable order.
  - The history is append only and never rewritten.

##### Interface

```json
{"task": "t1", "status": "ok"}
```

