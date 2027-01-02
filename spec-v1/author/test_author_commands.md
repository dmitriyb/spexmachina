# Author command tests

## Setup

- [[03fd19c5190b]]
- [[a37532f3eac7]]
- [[98d32528ba27]]

## Scenarios

### A1: Registration and help

- With the compiled binary, run `spex --help`, `spex node --help`, `spex edge --help`, `spex leaf --help`, `spex profile --help` and each of the nine surfaces with `--help`, and read the exit status and the listed subcommands. — [[448ed1064afa]], [[687473844807]]
- Run a bare `spex node`, `spex edge`, `spex leaf` and `spex profile`, and read the exit status and stdout of each. — [[c8a7b41ec17d]]

### A2: Exit codes

- On the fixture, make five runs: the successful [[e4ce2bde9c43]] of scenario N1, the refused one of scenario N4 with its undeclared type, one with a missing required flag, one pointed at a directory that holds no `project.json`, and one with a malformed `spec/profile.json`; read the exit code of each. — [[b18e8336febd]], [[bbc931ebce68]], [[749f8e9de193]], [[e41876a9ec68]]
- Read stderr of every non-zero run of the five for the one error line and for a usage block beside it, and read stdout of the refused one. — [[37c5deee1a78]]

### A3: Output when piped

- On the fixture, run `spex profile show | cat` and a successful `spex node add | cat`, parse each stdout with `jq`, and look in the first document for the profile and in the second for the `obligations` key of the write report; then make the same runs on a terminal and compare the documents and their layout. — [[738e732d8c9f]], [[59f5c9ed0e0d]], [[208ab76a56d8]], [[0bee983505b3]]

### A4: Determinism

- Run the [[1035b507e2d9]] of scenario N8 over each of two byte-identical copies of the fixture, then compare the two trees with each other, and the two stdouts, byte for byte. — [[1e785de2f5b2]]

## Edge Cases

### A5: The retired name of a rename

- Run the [[1035b507e2d9]] of scenario N8 on the fixture with stdout piped, and look under the `retired_name` key of the write report for `Comp1`. — [[5320fd149eff]]

### A6: The spec directory on every surface

- With two fixtures at different paths, run each of the nine surfaces with `--spec-dir` naming the second, and compare the first fixture byte for byte before and after every run. — [[8743af9e9963]]
