# Author command tests

## Setup

- [[8d5030a4d15c]]
- [[2383c8e91339]]
- [[4027cb8d7c04]]
- [[d7728bdb2455]]
- [[238bca8a43bf]]
- [[263f0a466ebf]]
- [[1cd3f7172325]]
- [[ce66caebf1be]]
- [[c3ef5468d6c6]]
- [[a69b1cf3a9f9]]
- [[89365d4fad26]]
- [[a43bbf9a6c38]]
- [[404a0b75073f]]
- [[f1a7cc13287b]]
- [[b38e8defa446]]

## Scenarios

### A1: The authoring surface

- **When** `spex --help`, `spex node --help`, `spex edge --help` and each of the nine surfaces with `--help` are run. — [[8d5030a4d15c]]
- **Then** every run exits 0; `spex --help` lists `node`, `edge`, `leaf`, `profile` and `migrate` among the subcommands; `spex node --help` lists `add`, `set`, `remove` and `rename`; `spex edge --help` lists `add` and `remove`; `spex leaf --help` lists `scaffold` and `spex profile --help` lists `show`; and a bare `spex node`, `spex edge`, `spex leaf` or `spex profile` prints that grouping's help and exits 0. — [[8d5030a4d15c]]

### A2: The refusal code and the input-error code

- **When** four runs are made: a successful `spex node add` (N1's), a refused one (N4's undeclared type), one with a missing required flag, and one with `--spec-dir` naming a directory holding no `project.json`. — [[fb0ec042b15b]], [[2383c8e91339]], [[4027cb8d7c04]]
- **Then** the codes are 0, 2, 1 and 1 respectively; a malformed `spec/profile.json` is a fifth run and exits 1. Every non-zero run puts one error line on stderr with no usage block beside it, and the refusal's error document, with its `fix`, on stdout. — [[fb0ec042b15b]]

### A3: One JSON document per run, compact when piped

- **When** `spex profile show | cat` and a successful `spex node add | cat` are run. — [[026efdba53c9]], [[8d7b259f723e]], [[238bca8a43bf]], [[d7728bdb2455]]
- **Then** each stdout is one compact JSON document — the profile, and the write report with its `obligations` key — parseable by `jq` with no prose around it; the same runs on a terminal pretty-print the same documents. — [[d7728bdb2455]], [[238bca8a43bf]], [[026efdba53c9]], [[56ee888cef95]], [[6b7687c3b3d8]], [[8d7b259f723e]]

### A4: Determinism

- **When** N8's `spex node rename` is run over each. — [[263f0a466ebf]]
- **Then** the two trees are byte-identical to each other afterwards, and the two stdouts are byte-identical. — [[263f0a466ebf]]

## Edge Cases

### A5: The retired name as a key

- [[f17e81df0b55]]
- **When** N8's `spex node rename` is run with stdout piped. — [[f17e81df0b55]], [[1cd3f7172325]]
- **Then** the write report carries a `retired_name` key holding `Comp1`. — [[1cd3f7172325]]

### A6: The spec directory on every surface

- **When** each of the nine surfaces is run with `--spec-dir` naming the second. — [[ce66caebf1be]]
- **Then** the first fixture is byte-identical before and after every run. — [[ce66caebf1be]]
