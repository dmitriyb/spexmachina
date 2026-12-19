# Registration tests

## Setup

- [[e7fa7c035d1a]]
- [[8e5093840727]]
- [[a4dbea7f6ad8]]
- [[f603d5a681df]]
- [[2fd8d1fa9b1e]]
- [[e5fc9c75d9ef]]
- [[102cd9d7d33b]]
- [[dddf8049ae22]]
- [[22295c565c6f]]
- [[833e7ae272f0]]
- [[c91906018abb]]
- [[5d00f71bcb77]]
- [[c011e999d4ac]]

## Scenarios

### S1

- [[b4bc322924da]]
- [[b1fea24ab391]]
- [[61300e30c290]]
- [[656788a3745b]]
- **When** `Register("input/valid-project.md", "spec")` is called. — [[24180f55c0b4]], [[b4bc322924da]]
- A file appears at `spec/proposals/YYYY-MM-DD-<slug>.md`, YYYY-MM-DD being today's date. — [[348ddae43b60]], [[b4bc322924da]], [[42ea495f06b4]], [[b1fea24ab391]]
- `<slug>` is the H1 heading lowercased, spaces replaced with hyphens, non-alphanumeric characters stripped. — [[b1fea24ab391]]
- The copied file's content is byte-for-byte identical to the source. — [[b4bc322924da]]
- File permissions on the copy are 0644 (`copyFile` opens with that mode; no test asserts it). — [[61300e30c290]]
- The [[c2674677ac57]] gains exactly one line: a `registered` event with `eid: "cafe1234:<stem>"`, `proposal: "<stem>"`, `git_head: "cafe1234"`, `<stem>` being the copied file's stem. — [[5d2ec91bc24b]], [[348ddae43b60]], [[656788a3745b]]
- Function returns nil error. — [[24180f55c0b4]]

### S3

- [[1c2cd70e15b8]]
- [[3d4a069bfd9c]]
- [[b36a47b19fcb]]
- **When** `Register("input/partial-project.md", "spec")` is called. — [[24180f55c0b4]], [[1c2cd70e15b8]]
- Function returns an error. — [[1c2cd70e15b8]]
- The error message names "Design decisions". — [[3d4a069bfd9c]], [[dddf8049ae22]]
- No file is written to `spec/proposals/`, and the [[c2674677ac57]] gains no line. — [[b36a47b19fcb]]

## Edge Cases

### E3b

- [[3e0a390fc5f6]]
- [[ad09c8c955f7]]
- **When** `Register` is called for the same proposal with the same git head. — [[24180f55c0b4]], [[3e0a390fc5f6]]
- The [[c2674677ac57]] still holds exactly one `registered` line for the stem. — [[3e0a390fc5f6]]
- The copy lands normally and the function returns nil error. — [[ad09c8c955f7]], [[24180f55c0b4]]
