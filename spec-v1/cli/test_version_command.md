# Version Command Tests

## Setup

- [[d46bae83f489]]
- [[f0702c66fd29]]
- [[56908ef0f8bd]]
- [[e6eb73437fa7]]
- [[2be0a1abfd88]]
- [[5d5bc1dd7b79]]
- [[cf510018353a]]

## Scenarios

### 1. [[283080bfd0cd]], built with ldflags

- [[8e3753b32906]]
- [[196401b7ca29]]
- [[e6eb73437fa7]]
- [[39b70e869cbb]]
- **Input**: `spex version` (built with ldflags above) — [[8e3753b32906]], [[196401b7ca29]], [[e6eb73437fa7]]
- **Expected**: Exit 0. Output contains: — [[39b70e869cbb]]
- [[62526d874338]]

### 2. [[283080bfd0cd]], built without ldflags

- [[bbb1b2ec10a7]]
- [[f7a573b9befa]]
- **Input**: `spex version` (built without ldflags) — [[bbb1b2ec10a7]], [[f7a573b9befa]]
- **Expected**: Exit 0. Output contains: — [[39b70e869cbb]]
- [[5f440911b399]]
- [[f7a573b9befa]]
- [[bbe38fd9eb53]]

### 3. `spex version --help`

- [[2376fd84ca66]]
- **Input**: `spex version --help` **Expected**: Exit 0. Stdout contains usage text for the version subcommand. — [[2376fd84ca66]]

### 4. [[283080bfd0cd]], stderr

- [[b45a34cc3e78]]
- **Input**: `spex version` — [[b45a34cc3e78]]
- **Expected**: Exit code 0. No output to stderr. — [[39b70e869cbb]], [[b45a34cc3e78]]

## Edge Cases

- **Extra arguments**: `spex version foo`. Expect exit 1, nothing on stdout, and `unknown command "foo" for "spex version"` on stderr. — [[3c09cb2fb9fc]], [[72be3ad404c8]]
- **Version as flag**: `spex --version`. Expect exit 1, nothing on stdout, and `unknown flag: --version` on stderr. — [[671dfb957758]], [[85ac1206365d]]
