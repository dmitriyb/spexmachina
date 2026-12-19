# Upgrade Command Tests

## Setup

- [[6d6af68c0ed5]]
- [[f42b82deaf89]]
- [[cdba7b1a3eb2]]

## Scenarios

- run bare [[766b86a25cc2]]; assert the stub's argv selects upgrade mode and carries the running binary's resolved path (symlinks evaluated) and the stamped current version, and its environment sets no version pin. — [[388b19b58919]], [[c45d3fc0bc4f]]
- run `spex upgrade --version vX.Y.Z --check`; assert the stub's environment carries `vX.Y.Z` in its version variable, its argv carries no version flag, and its argv carries the check flag as given. — [[ed2d64d5d065]], [[98f439c70447]], [[0c73041a4ec5]]
- run `spex upgrade --rollback` and assert the stub's argv carries it as given; run `--rollback` with `--version`, with `--check` and with `--dry-run`, and assert each exits with a usage error naming the flag to drop while the stub records no invocation. — [[0c73041a4ec5]], [[46238912a51f]]
- run `--check` and `--dry-run` and assert both set the same field; with the stub reporting a latest release older than the installed one, assert a warning and exit 0. — [[7925de3b3d55]]
- have the stub refuse a forward-only move; assert [[766b86a25cc2]] exits non-zero. — [[51187fe6ff3b]], [[46cbd1beeeef]]
- run `spex upgrade --force`; assert an unknown flag error and that the stub records no invocation. — [[e01ed1407fe9]], [[51de1b29ff91]]
- run [[766b86a25cc2]] from the `dev` build; assert the stub's argv carries no current-version argument. — [[b54ed4beebda]]
- run `spex --help`; assert it lists `upgrade`. — [[85ac1206365d]], [[a0584ee7aa56]]
