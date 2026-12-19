# Context resolver tests

## Setup

- [[2391af32cb78]]
- [[f537d3a69e8a]]
- [[2e43267e1c22]]
- [[b24a661c195e]]
- [[478de3be60af]]
- [[bbc1b0238951]]
- [[3389e80dcc3b]]
- [[acd96c6b6472]]
- [[efc2b04a4f45]]
- [[17e2e8bcd2d7]]
- [[96ab8aa89111]]
- [[4d2e2b1c8776]]
- [[f184dde7e487]]

### Fixture structure

- [[b812fcbd2bfb]]

## Scenarios

### S1

- [[983d0c908708]]
- [[9cf52be09db6]]
- [[4424a3bb9891]]
- [[2ec9f3ae19fa]]
- [[052d3745c727]]
- [[86a18e91ae2b]]
- **When** `ResolveContext(specDir, "aabbccddeeff")` is called. — [[6b79188dff4c]], [[9617751acd7b]]
- `ContextResult.ArchFile` is `"spec/alpha/arch_parser.md"` — [[983d0c908708]]
- `ContextResult.TestFiles` contains `"spec/alpha/test_components.md"` — [[4424a3bb9891]]
- `ContextResult.FlowFiles` contains `"spec/alpha/flow_pipeline.md"` — [[2ec9f3ae19fa]]
- `ContextResult.ModuleFile` is `"spec/alpha/module.json"` — [[052d3745c727]]
- `Eid` and `Event` (`added`) are Parser's `added` event's, `AfterHead` is `beef0001`, and `BeforeHead` is null — [[86a18e91ae2b]]

### S1b

- [[bf6419792c3b]]
- **When** `ResolveContext(specDir, "aabbccddeeff")` is called. — [[6b79188dff4c]], [[bf6419792c3b]]
- **Then:** the file set equals S1's; `Event` is `modified`, `AfterHead` is `cafe9999` and `BeforeHead` is `beef0001`, so `git diff beef0001 cafe9999 -- spec/alpha/arch_parser.md` runs on them. — [[bf6419792c3b]], [[86a18e91ae2b]]

### S1d

- [[b1974fa76a7b]]
- **When** `ResolveContext(specDir, "aabbccddeeff")` — or `"abc-123"` — is called. — [[6b79188dff4c]], [[b1974fa76a7b]], [[7ccebbad7f8f]]
- **Then:** the file set equals S1's; `BeforeHead` is null, `AfterHead` is `feed0002`, and `Eid` and `Event` are the second `modified` event's, not the `cafe9999`→`feed0002` increment. — [[b1974fa76a7b]], [[86a18e91ae2b]]

### S1c

- [[5f404d9a261a]]
- [[83de13ceae06]]
- **When** `ResolveContext(specDir, "ffeeddccbbaa")` is called. — [[6b79188dff4c]], [[83de13ceae06]]
- **Then:** the file set holds Builder's files as S1 holds Parser's; `Eid`, `Event`, `BeforeHead` and `AfterHead` are all null. — [[5f404d9a261a]]

### S2

- [[0be2749c5f2d]]
- **When** `ResolveContext(specDir, "abc-123")` is called. — [[6b79188dff4c]], [[7ccebbad7f8f]]
- **Then:** the result is identical to S1's. — [[0be2749c5f2d]]

### S5

- [[5798f2408053]]
- [[58f1c9982312]]
- [[9d4662ebe393]]
- [[141d6a8085a8]]
- **When** `ResolveContext(specDir, "999999999999")` is called. — [[6b79188dff4c]], [[141d6a8085a8]]
- **Then:** the result carries no spec file paths and reports name `Widget`, node_type `component`, module `alpha`, proposal `2026-08-01-task-journal`, last task `abc-777`, the `removed` event's `eid` and `event`, `after_head` `cafe1234` and `before_head` `beef0001`; no error is returned. — [[5798f2408053]], [[52154e63b9ce]], [[141d6a8085a8]]

## Edge Cases

### E2

- [[5565ffe01b23]]
- [[fba6838c13fb]]
- **When** `ResolveContext(specDir, "deadbeefdead")` is called. — [[6b79188dff4c]], [[5565ffe01b23]]
- **Then:** a not-found error naming `deadbeefdead` is returned, unlike S5's result. — [[5565ffe01b23]]
