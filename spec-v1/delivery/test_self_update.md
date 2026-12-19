# Self-Update Tests

## Setup

- [[fdf8c6369032]]
- [[a73fa20bc116]]
- [[22f60d3b3b87]]
- [[6273d04762c6]]
- [[7a70515f5175]]

## Scenarios

- run a golden upgrade; read the version the target reports and find the previous binary as the backup file next to it. — [[8264ca06c23e]], [[329fcbf7c8bc]], [[890ab2d72bf0]]
- run with the rollback flag after the golden upgrade and read the target's version and the exit status. — [[cf9c2b8fc01e]]
- serve a tampered archive; read the exit status, compare the target and the backup with their prior bytes and list the target directory for staged residue. — [[2d9c85ac1610]], [[21bddc7fe768]]
- run the dry-run and an already-up-to-date run; compare the target directory's listing and bytes before and after. — [[bb46c0d48eb4]]
- serve a latest older than the installed version; read the refusal, then add a force flag and read its rejection as an unknown option; nothing on disk moves. — [[83d0cbfb71ab]]
- pin an older version; read the notice and the installed version. — [[a0e56bfef535]]
- install a `dev`-stamped binary and run the latest path; read the warning and the signature check in the log. — [[da057b07b9a6]]
- make the target directory unwritable; read the message and find no sudo invocation. — [[b8251522b8ca]]
- introduce a one-byte divergence between the embedded and the released script and build. — [[d6f9a36c4790]]
