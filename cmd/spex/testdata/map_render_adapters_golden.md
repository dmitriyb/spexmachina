# Writer

## Responsibilities

- Each receipt names the task it settles.
- A failed apply exits with exit 1.
- Replay needs a stable order.
  - The history is append only and never rewritten.

## Interface

```json
{"task": "t1", "status": "ok"}
```

## Requirements

- Receipts — An adapter writes one receipt per task.
  - An adapter applies a changeset and writes one receipt per task.

