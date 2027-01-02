# Upgrade Command Tests

## Setup

- [[ea73abd01436]]
- [[d89215a60309]]
- [[4576021b998e]]

## Scenarios

- Run bare `spex upgrade` from the build with a stamped version; in the argv the stub captured, read the mode and the current-version argument, compare the target with the running binary's path with symlinks evaluated, and look in the captured environment for a version pin. — [[7893a14df118]], [[ac5d8cde773d]], [[e8e51fd4514a]]
- Run `spex upgrade --version vX.Y.Z --check`, a pinned check; look for the version in the environment and in the argv the stub captured, and for the check flag in the argv. — [[7fcc47120dc4]], [[4e40a228f7b0]], [[34fcf1c8a39d]]
- Run `spex upgrade --rollback` alone; look for the flag in the argv the stub captured. — [[4e40a228f7b0]]
- Run `spex upgrade --rollback` with `--version`, with `--check` and with `--dry-run`; read what each run prints, and look whether the stub captured an invocation. — [[7fe4a32c3390]], [[28d46f9bbadd]]
- Run `spex upgrade` with `--check` and with `--dry-run`; compare the field that each flag sets. — [[34fcf1c8a39d]]
- With a latest release older than the installed one, run the same two reports; read what the command says of it and the exit status. — [[0e69e9838a2d]]
- Let the stub refuse with a forward-only refusal; read the exit status of the command. — [[d9b24369710f]]
- Run `spex upgrade --force`; read what the command prints, and look whether the stub captured an invocation. — [[d3804ad23204]], [[82e08cc6babf]]
- Run `spex upgrade` from the `dev` build; look in the argv the stub captured for a current-version argument. — [[ac5d8cde773d]]
- Run `spex --help`; look for `upgrade` among the subcommands registered on the root command that it lists. — [[8da4fc5eb04f]], [[ec25e7008733]], [[626c964da524]]
