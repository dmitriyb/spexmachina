# Root Command Tests

## Setup

- [[799218ee816b]]
- [[7de1aafca442]]
- [[44b65823739e]]

## Scenarios

### No arguments

- With the compiled `spex` binary and every subcommand registered, run `spex` with no arguments, that is with an empty argument list; read the exit status and stdout, and look for a panic in the output. — [[13e1f3cac0fe]], [[626c964da524]], [[ec25e7008733]]

### Root `--help`

- With the compiled `spex` binary and every subcommand registered, run `spex --help`; read the exit status, and compare the output with that of `spex` with no arguments. — [[13e1f3cac0fe]]

### Unknown subcommand

- With the compiled `spex` binary, run `spex valdate`, a typo that matches nothing registered; read the exit status and the error on stderr. The `Did you mean` suggestion is not asserted by any test. — [[03f4cf59f3b2]], [[e5966e7dc176]]

### Inherited `--spec-dir`

- With the compiled `spex` binary and a valid spec directory at `./testdata/valid-spec`, run `spex validate --spec-dir ./testdata/valid-spec`; look at which spec directory the validate subcommand receives, the given one or the default. — [[2454e4cb9552]], [[ecd65fd6327b]]

### All subcommands registered

- With the compiled `spex` binary built from the registration list in `cmd/spex/main.go`, run `spex --help`; compare the subcommands in the output with that list. — [[8da4fc5eb04f]], [[ec25e7008733]], [[626c964da524]]
- [[0812c78fa0f4]]

### Subcommand `--help`

- With the compiled `spex` binary and the validate subcommand registered, run `spex validate --help`; read the exit status and stdout. — [[c3cb1d408f75]]

## Edge Cases

- Flags before the subcommand: run `spex --spec-dir ./foo validate`, and look at which spec directory the validate subcommand receives. — [[902e63bb2ca7]]
- Double dash: run `spex -- validate`, and read its output. — [[983836af809f]]
