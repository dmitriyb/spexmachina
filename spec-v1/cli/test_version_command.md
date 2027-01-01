# Version Command Tests

## Setup

- [[e03f11520c87]]
- [[d04dcfe1bba2]]
- [[0d2a92fe9a90]]

## Scenarios

### Injected values

- Run `spex version` on the build with injected values; read the exit status, and search the output for `v1.2.3`, `abc1234`, `2026-01-01T00:00:00Z` and a Go version string matching `go1.*`. — [[d04dcfe1bba2]], [[da558c890298]], [[176eff0044d0]], [[079a1fb620b0]], [[ebfa84d484e2]]

### Dev defaults

- Run `spex version` on the dev build; read the exit status, compare the version, the commit and the date in the output with their defaults, and search it for a Go version string matching `go1.*`. — [[0d2a92fe9a90]], [[176eff0044d0]], [[079a1fb620b0]], [[ebfa84d484e2]]

### Version `--help`

- With the compiled `spex` binary, invoked in any working directory, run `spex version --help`; read the exit status and stdout. — [[24060387a940]]

### Exit and stderr

- With the compiled `spex` binary, invoked in any working directory, run `spex version`; read the exit code and stderr. — [[ebfa84d484e2]], [[7e2c243a978f]]

## Edge Cases

- Extra arguments: run `spex version foo`; read the exit status, stdout and stderr. — [[1d19ed33b0ff]]
- Version as a flag: run `spex --version`; read the exit status, stdout and stderr. — [[25e041a96b89]]
