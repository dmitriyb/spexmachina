# Root Command Tests

## Setup

- [[5c613ac1ba26]]
- [[d7170f7aa59a]]
- [[15cd60128cc6]]
- [[e20a4a91f2fc]]
- [[f44eda99bf59]]
- [[55dbe5b19294]]
- [[7948300c7b0e]]
- [[d5a68e133f47]]

## Scenarios

### 1. No arguments

- [[760091e0d1d7]]
- **Input**: `spex` (no args) — [[39b70e869cbb]], [[85ac1206365d]], [[760091e0d1d7]]
- **Expected**: Exit 0 (exit 0). Stdout contains "Usage:" and names each subcommand of the registration list (`upgrade` among them), plus cobra's own `completion` and `help`. — [[39b70e869cbb]], [[85ac1206365d]], [[a0584ee7aa56]]

### 2. `--help`

- **Input**: `spex --help` — [[b6758cdfabc4]]
- **Expected**: Exit 0 (exit 0). Stdout equals scenario 1's. — [[39b70e869cbb]]

### 3. Unknown subcommand

- [[9b51d8762873]]
- **Input**: `spex valdate` (typo) — [[9b51d8762873]], [[72be3ad404c8]], [[25c215dc357e]]
- **Expected**: Exit 1 (failure exit). Stderr contains "unknown command" (on stderr). The did-you-mean line (cobra's) is not asserted. — [[49870db12722]], [[9b51d8762873]], [[72be3ad404c8]], [[25c215dc357e]]

### 4. `--spec-dir` inherited

- [[3c2e86291f38]]
- **Input**: `spex validate --spec-dir ./testdata/valid-spec` — [[3c2e86291f38]], [[ce2e4bb963fd]]
- **Expected**: The validate subcommand receives `./testdata/valid-spec` as the spec directory, not the default `spec/`. — [[3c2e86291f38]]

### 5. All subcommands registered

- **Input**: `spex --help` — [[85ac1206365d]], [[e8fd07f6d7b5]]
- **Expected**: Output names each subcommand of the registration list. — [[85ac1206365d]]

### 6. Subcommand `--help`

- [[5c2810e9813f]]
- **Input**: `spex validate --help` — [[5c2810e9813f]]
- **Expected**: Exit 0 (exit 0). Stdout contains validate-specific usage text and flags. — [[39b70e869cbb]], [[5c2810e9813f]]

## Edge Cases

- **Empty argv**: run with an empty argument list; assert no panic and that help is printed. — [[760091e0d1d7]]
- **Flags before subcommand**: `spex --spec-dir ./foo validate`. — [[86beb5d24086]]
- **Double-dash**: `spex -- validate`; assert `validate` is taken as an argument to the root, not a subcommand, and that help or an error is printed. — [[f9f903944598]]
