# Proposal command tests

## Setup

- [[e67b0c0e807a]]
- [[985221e2a143]]
- [[1d412e594d6e]]
- [[0bca4316b81a]]
- [[73997597134a]]
- [[b3094d86d801]]
- [[778bac1af65a]]
- [[00c7f7333a58]]
- [[fb0e6be1f54a]]
- [[cd9491bd66f8]]
- [[1247fd9c0ac8]]
- [[88cb19d6f97e]]
- [[134d006d364e]]
- [[e53181249875]]
- [[0009641083ac]]
- [[5366df6147ee]]
- [[5d1926da201e]]
- [[3807e2899977]]
- [[a5e8bbafaa3d]]
- [[778bac1af65a]]
- [[3874ee7cc6b6]]
- [[f7a0efc27655]]
- [[6bef5bd11d3a]]
- [[4015bd61a70f]]
- [[c755f7f3347e]]
- [[beebc0c8fa90]]
- [[2fbff44db784]]
- [[a338efcace19]]
- [[8227bd639e3f]]
- [[249df793d779]]
- [[7581998928f2]]

## Scenarios

### [[ac3c6ca0b337]]

#### S1

- [[b1fea24ab391]]
- [[656788a3745b]]
- [[accafedb7d88]]
- [[4f3de44c9145]]
- **When** `spex register input/new-change.md --git-head cafe1234` is executed in `tmpdir/`. — [[ac3c6ca0b337]]
- Exit code is 0. — [[ac3c6ca0b337]]
- `spec/proposals/` holds one new file, named with today's date and a slug of the proposal's H1 heading. — [[b4bc322924da]], [[348ddae43b60]], [[42ea495f06b4]], [[b1fea24ab391]]
- The [[c2674677ac57]] gains one `registered` event whose eid is `cafe1234:<stem>`, `<stem>` being the new file's stem. — [[5d2ec91bc24b]], [[348ddae43b60]], [[656788a3745b]]
- Stdout reports the registered filename (e.g., `registered: spec/proposals/2026-03-10-new-change.md`). — [[4f3de44c9145]]

#### S2

- **When** `spex register --spec-dir /tmp/myspec input/new-change.md --git-head cafe1234` is executed. — [[ac3c6ca0b337]]
- The proposal is copied to `/tmp/myspec/proposals/`. — [[348ddae43b60]]
- That project's [[c2674677ac57]], at the location the lifecycle pre-flight resolves for it, gains the `registered` event. — [[5d2ec91bc24b]], [[348ddae43b60]]
- Exit code is 0. — [[ac3c6ca0b337]]

#### S3

- [[5e1c79d50a7b]]
- [[b36a47b19fcb]]
- **When** `spex register input/invalid-proposal.md --git-head cafe1234` is executed. — [[ac3c6ca0b337]], [[5e1c79d50a7b]]
- Exit code is 1. — [[5e1c79d50a7b]]
- [[5e1c79d50a7b]]
- No file is created in `spec/proposals/`, and the [[c2674677ac57]] gains no line. — [[b36a47b19fcb]]

#### S4

- [[10c551ca3b02]]
- [[626d6a4c8c1b]]
- **When** `spex register` is executed (no proposal path, and no `--git-head` either). — [[626d6a4c8c1b]], [[10c551ca3b02]]
- Exit code is 1. — [[10c551ca3b02]]
- Stderr contains a usage message naming the missing proposal file path, not the missing `--git-head` (E7 has the flag's own message). — [[10c551ca3b02]]

#### S5

- [[f5cd7c943d9d]]
- **When** `spex register input/ghost.md --git-head cafe1234` is executed. — [[ac3c6ca0b337]], [[f5cd7c943d9d]]
- Exit code is 1. — [[f5cd7c943d9d]]
- Stderr contains a file-not-found error. — [[f5cd7c943d9d]]

### [[44a9d44c7eec]]

#### S6

- [[43af06c0ae20]]
- **When** `spex log` is executed with that JSON on stdin. — [[44a9d44c7eec]]
- Exit code is 0. — [[44a9d44c7eec]]
- Stdout contains the proposal filename and its task actions, one line each: action, id, status in parentheses, a tab, the title: — [[43af06c0ae20]]
- [[8115e8c246f8]]

#### S7

- [[4b5f10906275]]
- [[218da5b0558e]]
- **When** `spex log --json` is executed. — [[44a9d44c7eec]], [[4b5f10906275]]
- Exit code is 0. — [[44a9d44c7eec]]
- Stdout parses with `jq` and with `json.Unmarshal`. — [[4b5f10906275]]
- Its structure is `{"proposals": [{"filename", "title", "date", "tasks": [{"id", "status", "action", "summary"}]}]}`. — [[218da5b0558e]]

#### S8

- [[5d1926da201e]]
- [[09db29fe11e1]]
- **When** `spex log` is executed with that JSON on stdin. — [[44a9d44c7eec]], [[5d1926da201e]]
- Exit code is 0. — [[44a9d44c7eec]]
- Stdout is empty (human-readable) or `{"proposals":[]}` (JSON mode). — [[5d1926da201e]], [[09db29fe11e1]]
- Stderr is empty. (Empty stdin is S10.) — [[44a9d44c7eec]]

#### S9

- [[f89d4861b14e]]
- [[335c21e22fb4]]
- **When** `spex log --spec-dir /tmp/otherspec` is executed with that JSON on stdin. — [[44a9d44c7eec]], [[f89d4861b14e]]
- The proposal's title and type come from `/tmp/otherspec/proposals/<stem>.md`; the same stdin with no `--spec-dir` renders the entry as "proposal file missing". — [[696ab3ebfd38]], [[df18e76a922a]], [[335c21e22fb4]]
- Exit code is 0. — [[44a9d44c7eec]]

#### S10

- [[68f700d27406]]
- [[b592724ed5f6]]
- **When** `spex log` is executed with no data on stdin (e.g., `spex log < /dev/null`). — [[44a9d44c7eec]], [[68f700d27406]]
- Exit code is 1. — [[68f700d27406]]
- Stderr contains `spex log: no task data on stdin; pipe 'br list --json' or equivalent`. — [[b592724ed5f6]]

### [[2fcadf69c5c3]]

#### S11

- [[bd581f1c9ad5]]
- [[72f69023731a]]
- **When** `spex template project` is executed. — [[2fcadf69c5c3]], [[bd581f1c9ad5]]
- Exit code is 0. — [[2fcadf69c5c3]]
- Stdout starts with `# Project Proposal: <Project Name>`. — [[bd581f1c9ad5]]
- Stdout contains the `## Vision`, `## Modules`, `## Key requirements` and `## Design decisions` headings. — [[72f69023731a]]

#### S12

- [[cd2fb8df7d9b]]
- [[d6857ed36348]]
- **When** `spex template change` is executed. — [[2fcadf69c5c3]], [[cd2fb8df7d9b]]
- Exit code is 0. — [[2fcadf69c5c3]]
- Stdout starts with `# Change Proposal: <Title>`. — [[cd2fb8df7d9b]]
- Stdout contains the `## Context`, `## Proposed change` and `## Impact expectation` headings. — [[d6857ed36348]]

#### S13

- [[e1fb5bd5e5d9]]
- **When** `spex template unknown` is executed. — [[2fcadf69c5c3]], [[e1fb5bd5e5d9]]
- Exit code is 1. — [[e1fb5bd5e5d9]]
- Stderr contains: `proposal: unknown template type: "unknown"`. — [[e1fb5bd5e5d9]]

#### S14

- [[163e642e078e]]
- **When** `spex template` is executed (no type argument). — [[2fcadf69c5c3]], [[163e642e078e]]
- Exit code is 1. — [[163e642e078e]]
- Stderr contains a usage message asking for a template type (project or change). — [[163e642e078e]]

#### S15

- [[df72a5ea835a]]
- **When** `spex template project > /tmp/my-proposal.md` is executed (stdout redirected to file). — [[2fcadf69c5c3]], [[df72a5ea835a]]
- `/tmp/my-proposal.md` holds the project template and nothing else: no progress messages, no prompts. — [[bd581f1c9ad5]], [[df72a5ea835a]]
- Informational messages, if any, are on stderr. — [[df72a5ea835a]]

### End-to-end pipeline

#### S16

- [[be8aa5ffff89]]
- `spex template change > /tmp/new-proposal.md` (generate template). — [[2fcadf69c5c3]], [[cd2fb8df7d9b]]
- Fill in required sections in `/tmp/new-proposal.md` with real content. — [[0296fbed1ca3]], [[de87285f0fac]], [[b7a2988efb50]]
- `spex register /tmp/new-proposal.md --git-head cafe1234` (register the filled-in proposal). — [[ac3c6ca0b337]]
- `spex log --json` with one task record on stdin whose `labels` carry `spec_proposal:<stem>`, the stem being the filename step 3 reported without `.md` (view history). — [[44a9d44c7eec]], [[4b5f10906275]]
- Step 3 exits 0. — [[ac3c6ca0b337]]
- Step 4's output holds the registered proposal, with that one task under it and `title` equal to the registered file's H1. — [[696ab3ebfd38]]
- Step 4 run without the tagged record does not list the proposal; with empty stdin it exits 1, as in S10. — [[5d1926da201e]], [[68f700d27406]]

#### S17

- **When** `spex register input/new-change.md --git-head cafe1234` is executed. — [[ac3c6ca0b337]]
- The command reads a file, writes its copy under `spec/proposals/` and no other file, and exits 0 or 1. — [[f5cd7c943d9d]], [[b4bc322924da]], [[348ddae43b60]]
- No interactive prompts. No network calls. Outside the spec directory only the `registered` event appears, in the [[c2674677ac57]] the lifecycle pre-flight resolves (see S2). — [[348ddae43b60]], [[5d2ec91bc24b]]
- It runs unattended from a shell script and in a CI pipeline. — [[ac3c6ca0b337]]

## Edge Cases

### E1

- **When** `spex register input/new-change.md --git-head cafe1234` is executed. — [[ac3c6ca0b337]]
- The file appears in `/tmp/shared-proposals/`. — [[b4bc322924da]]
- Exit code is 0. — [[ac3c6ca0b337]]

### E2

- [[14480a8e3378]]
- **When** `spex register input/new-change.md --git-head cafe1234` is executed. — [[ac3c6ca0b337]], [[14480a8e3378]]
- Exit code is 1. — [[14480a8e3378]]
- Stderr contains a permission-denied error. — [[14480a8e3378]]
- The source proposal file's bytes are unchanged. — [[f5cd7c943d9d]]

### E3

- [[78ec2dc80278]]
- **When** `spex log | cat` is executed. — [[44a9d44c7eec]]
- Output contains no ANSI escape sequences. — [[44a9d44c7eec]]
- Output parses as plain text. — [[44a9d44c7eec]]

### E4

- **When** `spex register <path> --git-head cafe1234`, `spex log` (with a task on stdin labelled `spec_proposal:<stem>` for the file just registered), and `spex template` are each run without `--spec-dir`. — [[ac3c6ca0b337]], [[44a9d44c7eec]], [[2fcadf69c5c3]]
- Each of the three uses `spec/` under the working directory as its spec directory. — [[21bc124a46c0]]
- The title [[44a9d44c7eec]] renders for that stem is the H1 of the file [[ac3c6ca0b337]] wrote. — [[696ab3ebfd38]]

### E5

- **When** `spex register a.md --git-head cafe1234` and `spex register b.md --git-head cafe1234` are executed concurrently. — [[ac3c6ca0b337]]
- Both exit 0. — [[ac3c6ca0b337]]
- `spec/proposals/` contains both registered files. — [[b4bc322924da]]
- Neither run fails on directory creation or on the other's write (the files have distinct names). — [[b4bc322924da]]

### E6

- [[20e3afb9c0de]]
- **When** `spex register input/new-change.md --git-head cafe1234` is executed a second time on the same day. — [[ac3c6ca0b337]], [[20e3afb9c0de]]
- Exit code is 1 (target file already exists). — [[20e3afb9c0de]]
- [[20e3afb9c0de]]
- The registered file's bytes are unchanged. — [[20e3afb9c0de]]

### E7

- [[954d2fd146fd]]
- [[75b11241c327]]
- **When** `spex register input/new-change.md` is executed with the flag omitted entirely. — [[ac3c6ca0b337]], [[75b11241c327]]
- Exit code is 1. — [[75b11241c327]]
- [[75b11241c327]]
- no `":<stem>"` eid appears. — [[b36a47b19fcb]]

### E8

- [[7e10d986a408]]
- **When** `spex register input/new-change.md --git-head zznothex` is executed (also: an empty value, and a value shorter than 7 characters). — [[ac3c6ca0b337]], [[954d2fd146fd]]
- Exit code is 1. — [[954d2fd146fd]]
- Stderr carries the pre-flight message naming the expected form, the one `spex plan` gives for the same flag. — [[7e10d986a408]]
- No file is created in `spec/proposals/`, and the [[c2674677ac57]] gains no line. — [[b36a47b19fcb]]

### E9

- [[7f6ddc8984d9]]
- **When** `spex log` is executed. — [[44a9d44c7eec]], [[7f6ddc8984d9]]
- Exit code is 1. — [[7f6ddc8984d9]]
- Stderr carries `spex log: parse task JSON: <detail>`, not the message of S10. — [[7f6ddc8984d9]]
- Stdout is empty. — [[7f6ddc8984d9]]
