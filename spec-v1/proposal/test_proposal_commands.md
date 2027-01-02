# Proposal command tests

## Setup

- [[2fcde7bf851d]]
- [[eb304e9aec33]]
- [[43fe4f460d44]]
- [[a000ffeecd0f]]

## Scenarios

### S1: A valid proposal

- To test the registration of a valid proposal via the CLI, run `spex register input/new-change.md --git-head cafe1234` in `tmpdir/`. Read the exit status, stdout and the name of the new file in `spec/proposals/`, and look in the [[c2674677ac57]] for the new `registered` event and compare its `eid` with the head `cafe1234` that the flag gave. — [[8293f5dc79d3]], [[0f9c517d8ab4]], [[090344883a88]], [[572251a63670]], [[45bb7c0a778f]], [[170405106d42]], [[654158a7dcaf]], [[eb304e9aec33]]

### S2: An explicit spec directory

- [[90abba6aa47a]]
- To test the registration with an explicit spec directory, take a spec directory at the non-default location `/tmp/myspec/`, and run `spex register --spec-dir /tmp/myspec input/new-change.md --git-head cafe1234`. Read the exit status, `/tmp/myspec/proposals/` and the [[c2674677ac57]] of that project. — [[8293f5dc79d3]], [[a542a59b150e]], [[90abba6aa47a]], [[eb304e9aec33]]

### S3: A validation failure

- To test the registration with a validation failure, run `spex register input/invalid-proposal.md --git-head cafe1234`, where `invalid-proposal.md` has the headings `## Background` and `## Plan`, from which neither the project nor the change type is detectable. Read the exit status and stderr, and compare `spec/proposals/` and the [[c2674677ac57]] with their state before the run. — [[8293f5dc79d3]], [[45517e99fd46]], [[3f20afd80f38]], [[657c0bb03139]]

### S4: A missing file argument

- To test the registration with a missing file argument, run `spex register` with no arguments after `register`, so with no proposal path and no `--git-head` either. Read the exit status, and read on stderr which of the two absent inputs the message is about. — [[8293f5dc79d3]], [[f380c6bf586c]]

### S5: A nonexistent file

- To test the registration of a nonexistent file, run `spex register input/ghost.md --git-head cafe1234`, where the path `input/ghost.md` does not exist; read the exit status and stderr. — [[8293f5dc79d3]], [[ea3f52aeeca9]], [[3f20afd80f38]]

### S6: The history in human-readable format

- [[6850ab37d1ce]]
- [[5523fe105b75]]
- To test the human-readable format, run `spex log` with task JSON on stdin that carries tasks labelled `spec_proposal:2026-02-23-spex-machina`, while `spec/proposals/` contains `2026-02-23-spex-machina.md`. Read the exit status and compare stdout with the example. — [[e55ba727ce83]], [[6850ab37d1ce]], [[5523fe105b75]]

### S7: The history in JSON format

- To test the JSON format, run `spex log --json` in the state of S6 and with its stdin. Read the exit status, parse stdout as JSON with `jq` or `json.Unmarshal`, and compare its structure with the JSON envelope. — [[e55ba727ce83]], [[fe923dcf69ad]], [[3ae0db99abe6]]

### S8: No labelled task

- [[854412d10824]]
- [[77f676700ae5]]
- To test [[44a9d44c7eec]] with an empty proposals directory, and with any other content of `spec/proposals/`, run `spex log` in human-readable and in JSON mode with a non-empty task listing on stdin in which no task carries a `spec_proposal:` label. Read the exit status, stdout and stderr. — [[e55ba727ce83]], [[854412d10824]], [[77f676700ae5]]

### S9: The history with an explicit spec directory

- To test [[44a9d44c7eec]] with an explicit spec directory, take a proposal file at `/tmp/otherspec/proposals/<stem>.md` and task JSON with a task labelled `spec_proposal:<stem>`, and run `spex log --spec-dir /tmp/otherspec` with that JSON on stdin. Read the exit status and the title and type of the proposal. — [[e55ba727ce83]], [[85046e81a4ee]]
- Run `spex log` with the same stdin and no `--spec-dir`, and read how the entry of the proposal is rendered. — [[4c66ae9dd943]], [[d0314867e700]], [[fab4ce0db892]]

### S10: Empty stdin

- To test [[44a9d44c7eec]] with empty stdin, run `spex log` with no data on stdin, for example `spex log < /dev/null`; read the exit status and stderr. — [[e55ba727ce83]], [[2cddd3edd2f2]]

### S11: The project template

- To test the output of the project template, run `spex template project` with no preconditions; read the exit status, and compare the first line, the headings and the whole of stdout with the template. — [[cbfa64e4ac38]], [[6b132d7f697c]], [[b7614973bca1]], [[31e23a4ee936]]

### S12: The change template

- To test the output of the change template, run `spex template change` with no preconditions; read the exit status, and compare the first line, the headings and the whole of stdout with the template. — [[cbfa64e4ac38]], [[6b132d7f697c]], [[b7614973bca1]], [[a69ff2cce664]]

### S13: An invalid template type

- To test an invalid template type argument, run `spex template unknown` with no preconditions; read the exit status and stderr. — [[cbfa64e4ac38]], [[37733f817916]]

### S14: A missing template type

- To test a missing template type argument, run `spex template` with no type argument and with no preconditions; read the exit status and stderr. — [[cbfa64e4ac38]], [[e6a78b016414]]

### S15: Template output in a pipe

- To test the case of redirected output, run the command of S11 with no preconditions and with stdout redirected to a file, `spex template project > /tmp/my-proposal.md`; search `/tmp/my-proposal.md` for anything missing from the template or standing around it. — [[b7614973bca1]], [[31e23a4ee936]]

### S16: End-to-end round trip from register to log

- Start from an empty `spec/proposals/` directory, and generate the template with `spex template change > /tmp/new-proposal.md`. — [[6b132d7f697c]], [[b7614973bca1]]
- Fill in the required sections in `/tmp/new-proposal.md` with real content. — [[e1b5f6835f9e]]
- Register the filled-in proposal with `spex register /tmp/new-proposal.md --git-head cafe1234`; read the exit status and the reported filename. — [[8293f5dc79d3]], [[0f9c517d8ab4]]
- View the history with `spex log --json`, with one task record on stdin whose `labels` carry `spec_proposal:<stem>`, the stem being that of the filename the registration reported. Look in the JSON array for the newly registered proposal, the tasks under it and its `title`. Run the same command with empty stdin and read the exit status. — [[854412d10824]], [[e8c59afe6e56]], [[f086a9af20c9]], [[643fc5a6a68f]], [[e55ba727ce83]]

### S17: The composability contract

- [[bd0df8a98583]]
- To test the composability contract, run `spex register input/new-change.md --git-head cafe1234`. Watch the run for prompts and network calls, read the exit status, and compare the files inside and outside the spec directory with their state before the run. — [[bd0df8a98583]], [[45bb7c0a778f]], [[da89c14bb51e]], [[a542a59b150e]], [[90abba6aa47a]], [[8293f5dc79d3]], [[eb304e9aec33]]

## Edge Cases

### E1: A symlinked proposals directory

- [[e3b52ffb67bb]]
- Make `spec/proposals` a symlink to `/tmp/shared-proposals/` and run `spex register input/new-change.md --git-head cafe1234`; read the exit status and list `/tmp/shared-proposals/`. — [[e3b52ffb67bb]], [[8293f5dc79d3]]

### E2: A read-only proposals directory

- Give the existing `spec/proposals/` the permissions 0555, read and execute only, and run `spex register input/new-change.md --git-head cafe1234`; read the exit status and stderr, and compare the original proposal file with its bytes before the run. — [[e3b62f7f63d9]], [[3f20afd80f38]], [[8293f5dc79d3]]

### E3: Log output in a pipe

- [[23d91dc08bdd]]
- Run `spex log | cat`, so that stdout is piped to another process and is not a terminal; search the output for ANSI escape sequences and parse it as plain text. — [[23d91dc08bdd]]

### E4: The shared default of the spec directory

- [[4c66ae9dd943]]
- In a working directory that contains `spec/proposals/` with existing proposals, run each of `spex register <path> --git-head cafe1234`, `spex log` and `spex template` without `--spec-dir`, giving `spex log` a task on stdin labelled `spec_proposal:<stem>` for the file just registered. Look at the directory each command uses, and compare the title in the history with the registered file. — [[4c66ae9dd943]], [[a542a59b150e]], [[643fc5a6a68f]]

### E5: Concurrent registrations of different proposals

- [[7308ac5f85b5]]
- Take two valid proposal files `a.md` and `b.md`, and run `spex register a.md --git-head cafe1234` and `spex register b.md --git-head cafe1234` concurrently; read both exit statuses and list `spec/proposals/`. — [[7308ac5f85b5]], [[8293f5dc79d3]]

### E6: A second registration of the same proposal

- To check the idempotency of the registration, take a valid proposal that has already been registered and run `spex register input/new-change.md --git-head cafe1234` a second time on the same day; read the exit status and stderr, and compare the registered file with its bytes before the second run. — [[98da4561c86f]], [[3f20afd80f38]], [[8293f5dc79d3]]

### E7: No git head

- Run `spex register input/new-change.md` with the flag `--git-head` omitted entirely; read the exit status and stderr, and compare `spec/proposals/` and the [[c2674677ac57]] with their state before the run. — [[4a33408a7b01]], [[c26716dc3ba3]], [[657c0bb03139]], [[8293f5dc79d3]], [[eb304e9aec33]]

### E8: A malformed git head

- Run `spex register input/new-change.md --git-head zznothex`, then run it with an empty value of `--git-head` and with a value shorter than 7 characters. For each run read the exit status and stderr, and compare `spec/proposals/` and the [[c2674677ac57]] with their state before the run. — [[4a33408a7b01]], [[c26716dc3ba3]], [[657c0bb03139]], [[8293f5dc79d3]], [[eb304e9aec33]]

### E9: Malformed task JSON on stdin

- Run `spex log` with non-whitespace data on stdin that is not task JSON, for example a truncated `br list --json` payload; read the exit status, stderr and stdout, and compare the message with that of S10. — [[742fd2aaef51]], [[2cddd3edd2f2]], [[e55ba727ce83]]
