# Changeset builder tests

## Setup

- [[7c70f403846d]]
- [[3fd883998626]]
- [[a5837db5da9e]]
- [[438da49a8fa1]]
- [[5d72cc839b13]]
- [[c87ca1fd5b48]]
- [[2e50174b3e57]]
- [[ebca27225f70]]
- [[15ed184b61d0]]
- [[ecb2ffa7d603]]
- [[6a190ede1f6d]]
- [[ada72da05272]]
- [[d68c9c2cf8e7]]
- [[7f5e7f8938f6]]
- [[14cdd5f1670e]]
- [[c8ae6477c140]]
- [[43c02170d4a6]]
- [[3a61720f57a1]]
- [[c6701b4ddc25]]
- [[662e606ba09b]]
- [[4d417e4f1c44]]
- [[29c0bbd94f1b]]
- [[7fd0d5e989e5]]
- [[8d3730172926]]
- [[cdf22c1fdbb1]]
- [[8eb6a957815c]]
- [[7facf340dee6]]
- [[bc399b2aa116]]
- [[693946db3a94]]
- [[d15f8ecf7404]]
- [[f9842ab03b90]]
- [[e712fbd0771e]]
- [[0ee6f9e29f7b]]
- [[c73e9504ce42]]
- [[001998b11f48]]
- [[e02ab3b4fb1a]]
- [[d2b62b5efd3e]]

### Fixtures

- [[49e0ed16dfed]]

## Scenarios

### Canonical field order and version

- [[bf4fcae2e7a6]]
- [[d74c862ebaff]]
- Build a changeset from a single-create action batch. — [[4c1146bb7287]]
- Assert `"version": 4` at the top, `git_head` set to the fixed SHA, and on every op the field order `op_id`, `type`, `spec_node_kind`, `spec_node_id`, `spec_hash`, `idempotency`, `parent`, `deps`, `priority`, `title`, `body`, `target`, `labels`, `reason`. — [[d74c862ebaff]], [[2d59a6d77833]], [[bf4fcae2e7a6]]
- Assert the single create's JSON carries no `spec_hash` key. — [[bf4fcae2e7a6]]
- Run the same assertion over a batch carrying one create, one retarget and one close, and assert the retarget's `deps` are serialized before its `target`. — [[cfff4db4225b]], [[bf4fcae2e7a6]]
- Assert each ref object's key names on the wire, `{"ref":"op","op_id":…}` and `{"ref":"task","task_id":…}`, and that no ref carries any further key. — [[861100c4e231]], [[25bab7ffda4f]], [[e1ee34a827a1]]
- Assert the in-batch dep's key is `op_id` by name. — [[8caadc29e78d]]
- Build the same inputs twice and assert byte-identical output. — [[c4466be79a4a]], [[fb25e2e603ab]]

### Proposal epic parents every non-epic create

- [[b70aed82892e]]
- Assert the first op is `type: create` with `spec_node_kind: proposal_epic` and `idempotency.label: "spex:<reg-head>:<slug>"`, and the two following creates' `parent` is `{"ref":"op","op_id":"<epic op_id>"}`. — [[b70aed82892e]], [[dd43e49665b6]], [[2202f77f9d64]], [[431df0828490]], [[f430f6f23aa3]], [[abc3289a64de]]
- With the fold pairing an epic task with the registered event, assert no epic create is emitted and every create's parent is `{"ref":"task","task_id":"<epic task>"}`. — [[80b79be88788]], [[f711cad68d81]], [[b70aed82892e]], [[4ff5b9666326]], [[abc3289a64de]]
- With the fold pairing an epic task and no registration at all, the legacy shape, assert the same parents and no error. — [[80b79be88788]], [[a1f655c3a65b]], [[e8a450bc9994]], [[f711cad68d81]]
- With no epic pairing and no registration for the proposal, assert `Builder.Build()` returns an error naming the slug. — [[191964a8e3f8]]
- Assert the first and last cases as a pair: they share an empty fold and differ only in the registration. — [[e8a450bc9994]]

### In-batch dep chain

- [[d5a14d633be9]]
- A's create has empty `deps`. — [[d5a14d633be9]]
- B's create has `deps: [{"ref":"op","op_id":"<A op>"}]`. — [[d5a14d633be9]]
- C's create has `deps: [{"ref":"op","op_id":"<B op>"}]`. — [[d5a14d633be9]]
- no layer edge joins them, the batch holding components only. — [[997bcd15ff27]]

### Layer edges in the profile's order

- [[fdf761c0c788]]
- the file order is the epic, then F1 and F2 (lex order), then A, B, C, then T. — [[f430f6f23aa3]]
- F1 and F2 carry no deps. — [[3f6c639cd1b1]], [[b0c630a729b3]]
- A's `deps` is exactly `[{"ref":"op","op_id":"<F1>"}, {"ref":"op","op_id":"<F2>"}]`, F1 once; B's is F1, F2, A; C's is F1, F2. — [[c29f31bc69e9]], [[fdf761c0c788]]
- T's `deps` is A, B, C as `ref:op` and names neither flow. — [[fdf761c0c788]]
- Rerun with F1 and F2 removed from the batch and assert A, B and C carry spec-graph deps alone while T still carries A, B, C. — [[fdf761c0c788]], [[3f6c639cd1b1]]
- Rerun under a profile whose plan-relevant list reads `component, data_flow, test_section` and assert `Build()` returns an error naming A and F1. — [[f67213ba74ee]], [[0b5408279790]]
- Rerun under a profile that appends an `endpoint` type to the list, with one `endpoint` create E in the batch, and assert E is emitted last among the non-cleanup creates with `spec_node_kind: "endpoint"` and deps naming T as `ref:op`; then strike `endpoint` from the list, keep the create, and assert `Build()` errors naming the kind. — [[48567ebfba41]], [[57deb589e08f]], [[a706d16040c6]], [[01a56ae34889]]

### Live-task dep

- [[bedcee517e80]]
- Assert X's create has `deps: [{"ref":"task","task_id":"<Y's task>"}]`; repeat with the task listed as `in_progress` and assert the same ref. — [[bedcee517e80]]

### Finished-task dep

- [[96f049f7bd95]]
- Assert X's `deps` is empty. — [[96f049f7bd95]]
- Seed no `task_closed` event for the task. — [[c4184919f2c1]]

### Unresolvable dep

- [[42ae5ab1bf28]]
- Assert `Builder.Build()` returns an error naming Z. — [[42ae5ab1bf28]], [[2361be2aa3b5]], [[a1438915294d]], [[b724352b3ad9]], [[99f702ffc897]]

### Retarget op

- [[35810a3e3580]]

#### Assert the resulting op carries

- `type: "retarget"`. — [[fe4b27907f47]]
- X's identity hash. — [[6c5ba22ce5b9]], [[9cc904da84e0]]
- X's new content hash. — [[6c5ba22ce5b9]], [[bdb39ea6814a]]
- `deps`: the two recomputed refs, one `ref:op` and one `ref:task`. — [[a16213088be5]], [[861100c4e231]]
- `target: {"ref":"task","task_id":"spexmachina-hun"}`, serialized after `deps`. — [[6c5ba22ce5b9]], [[7efe6181e066]], [[cfff4db4225b]]
- `labels: ["spex:<git_head>:<its op_id>"]` and no `idempotency` field. — [[309b991dce89]], [[7cb6babb37c0]], [[5c1474d430e2]], [[9948beb9f2be]], [[741bfa63c47b]], [[b8e4485b035a]]
- no `parent`, no `priority`, no `body`. — [[eeeb10b91184]], [[bf8ee6e365b4]]
- Build two retargets in one batch and assert their labels differ. — [[9948beb9f2be]]
- Build a batch of only retargets with the fold already pairing an epic and assert it emits no close op and no epic op. — [[f6c52599965a]], [[f711cad68d81]]

### Absorbed array

- [[c205cc8b163c]]
- no op in `ops` names N, and no absorb rule was consulted. — [[3c61ec5cdd04]], [[a339f5ab7e86]]
- the top-level `absorbed` array carries N's entry verbatim: node, before hash, after hash, reason R, in canonical field order. — [[6be251807cbc]], [[c205cc8b163c]], [[7355a7f6edc9]]
- with no absorbed entries the `absorbed` key is an empty array (or omitted: assert whichever the canonical form fixes), and byte-identical output still holds. — [[c4466be79a4a]]

### Priority

- [[73b5c28822ef]]
- Assert the create op's `priority` is `1`. — [[73b5c28822ef]], [[2bd276dbc1a5]]
- Assert `priority` is `plan.FallbackPriority`. — [[4ed3f64d9f37]], [[54a1d8256f8d]]
- Assert `priority` is `2`. — [[73b5c28822ef]], [[4ed3f64d9f37]]

### Modified node's plain create and no lineage

- [[8eb6a957815c]]
- [[3c22102087e1]]
- the changeset carries no close op, and `spexmachina-abc` is named nowhere in the document. — [[12ff59a8d207]], [[8c5f403d518f]], [[f6c52599965a]]
- the create op's `deps` carries only what Q's spec-graph edges resolve to, with no `{"ref":"task","task_id":"spexmachina-abc"}` entry, typed or otherwise. — [[a7a0de572d6f]], [[3c22102087e1]], [[2766cf5a80ae]]
- the create op's `idempotency.label` is `spex:<git_head>:<its op_id>`, with an empty fold as well as a populated one. — [[7cb6babb37c0]], [[0e38ddc26373]], [[96c20fe04abb]], [[e930a9dea7ac]], [[741bfa63c47b]], [[309b991dce89]], [[709341971020]]
- Rerun the fixture with the pairing's task listed as open and assert a single retarget op, again with no close and no lineage dep. — [[87e3c894b772]], [[bf8ee6e365b4]], [[35810a3e3580]], [[f6c52599965a]], [[12ff59a8d207]], [[3c22102087e1]]
- Both runs check no lineage in the tracker and history in the event chain. — [[3c22102087e1]], [[9bdb657af1e1]]

### Cleanup create

- [[ec49fb51da39]]

#### Assert the resulting create op carries

- `spec_node_kind: "cleanup"`. — [[ec49fb51da39]]
- `title: "Code cleanup: m/X"`, the reason verbatim and not the `"<module>: <node>"` form. — [[b1f7819aa163]], [[fafe85a66c0d]], [[134e444069fa]]
- `deps` empty, and in any batch nothing naming the finished task; the "Cleanup layer" scenario below covers the layer edges. — [[a7a0de572d6f]], [[96f049f7bd95]]
- no `labels` key. — [[b95be88e0473]], [[5c1474d430e2]], [[32a5eddf3c82]]
- `idempotency.label: "spex:<git_head>:<its own op_id>"`, the event its `task_created` references. — [[4b99d2ee5948]], [[c229d9896245]], [[9948beb9f2be]], [[0e38ddc26373]], [[a35a4ba6f3fe]]
- no close op naming the removed node anywhere in the changeset. — [[8c5f403d518f]], [[12ff59a8d207]]
- `priority: 3` (`plan.FallbackPriority`). — [[2e1c20cdbdce]]

### Cleanup layer after the previous layer

- [[511717c6db6c]]
- the two cleanup ops are the last creates, their order decided by the lex tiebreak on `spec_node_id`. — [[431df0828490]], [[ff800b84f4c9]]
- each cleanup's `deps` is exactly `[{"ref":"op","op_id":"<T>"}, {"ref":"task","task_id":"spexmachina-hun"}]`. — [[fdf761c0c788]], [[511717c6db6c]]
- neither cleanup names the other. — [[fdf761c0c788]]
- Rerun with T removed and assert each cleanup names the two component creates instead. — [[fdf761c0c788]]
- Rerun with a batch holding one cleanup action and nothing else, and assert its `deps` is empty. — [[996f23ca1a92]], [[e773fb1c1072]], [[a7a0de572d6f]], [[96f049f7bd95]]

### Prior-batch removal

- [[bfaa52f06d89]]
- Assert the cleanup op's `idempotency.label` is `spex:E1`, read from the fold. — [[bfaa52f06d89]], [[a35a4ba6f3fe]], [[0e38ddc26373]]
- `deps` names nothing for the finished task. — [[a7a0de572d6f]], [[96f049f7bd95]]
- `priority: 3` (`plan.FallbackPriority`). — [[2e1c20cdbdce]], [[4ed3f64d9f37]], [[54a1d8256f8d]]
- Vary the fixture so the node's `removed` event `E1` is followed by an `added` event, the node now removed a second time, and assert the label is this op's own `spex:<git_head>:<op_id>`, not `spex:E1`. — [[a35a4ba6f3fe]], [[4b99d2ee5948]], [[bfaa52f06d89]]

### Op ids across a batch mixing every kind

- [[7e8415932471]]
- Assert every op_id is `op-<kind>-<key>`: `op-component-<hash>` and `op-data_flow-<hash>` for the conventional creates, `op-cleanup-<hash>` for the cleanup, `op-retarget-<hash>` for the retarget, `op-close-<task_id>` for each close, and `op-proposal_epic-<proposal ref>` for the epic when one is emitted, and that no two ids collide. — [[7e8415932471]], [[4bf61ab6d93c]]
- Assert the file order is creates, then retargets, then closes, the creates layered. — [[39e24800f042]]
- Add a second component create to the batch and rebuild, and assert every op already present keeps its op_id byte for byte. — [[9125121885b6]], [[741bfa63c47b]]
- Assert the cleanup create's `idempotency.label` embeds the cleanup op's own `op_id` as read out of the emitted document, and that no label anywhere in the document embeds a close op's id. — [[9948beb9f2be]], [[4b99d2ee5948]], [[96c20fe04abb]], [[e930a9dea7ac]]

### Byte-identical output through all four components

- **Exercised together**: RefResolver; topological sorter; idempotency labeler; changeset builder. — [[b79bf9d58e34]], [[861100c4e231]], [[b70aed82892e]], [[32659449120a]], [[431df0828490]], [[89c1b340f844]], [[ff800b84f4c9]], [[1aa73828138f]], [[45e6ed00f138]], [[bf4fcae2e7a6]], [[5a775da01f8a]]
- the first and second `changeset.json` outputs are byte-identical, SHA-256 equal. — [[c4466be79a4a]], [[fb25e2e603ab]]
- each create's `idempotency.label` is `spex:<eid>` of its referent event, `<git_head>:<its own op_id>` for node-bearing creates and the registered event's eid for the epic, and the retarget's `labels` entry follows the same derivation. — [[0e38ddc26373]], [[96c20fe04abb]], [[e930a9dea7ac]], [[7cb6babb37c0]], [[309b991dce89]], [[5c1474d430e2]], [[741bfa63c47b]], [[9948beb9f2be]], [[a35a4ba6f3fe]], [[4b99d2ee5948]], [[32a5eddf3c82]], [[2202f77f9d64]], [[d2b62b5efd3e]], [[30ee10dbb49a]], [[b8e4485b035a]]
- each op's `deps` carries the expected ref shape. — [[861100c4e231]]
- each op appears in topologically valid order with the lex tiebreak respected. — [[32659449120a]], [[ff800b84f4c9]], [[fb25e2e603ab]], [[07e1895deb17]]

### Dep classification through `Builder.Build()`

- **Exercised together**: RefResolver classifies, topological sorter orders, changeset builder composes or refuses. — [[32659449120a]], [[45e6ed00f138]]
- with the unresolvable dep removed: the dependent create's `deps` array contains exactly the two ref shapes, each with its fields, and the in-batch predecessor op appears earlier in the changeset than its dependent. — [[861100c4e231]], [[32659449120a]]
- with the unresolvable dep present: `Builder.Build()` errors naming the spec_node_id, and no partial changeset is written. — [[42ae5ab1bf28]], [[2361be2aa3b5]], [[a1438915294d]], [[249cd37778e3]]

### Cycle through `Builder.Build()`

- [[a3887928e12b]]
- **Exercised together**: RefResolver classifies both deps as `ref:op`, topological sorter runs Kahn's algorithm over them, changeset builder propagates its error. — [[89c1b340f844]], [[4931160bb544]], [[a3887928e12b]]
- `Builder.Build()` returns a non-nil error naming both spec_node_ids in the cycle. — [[a3887928e12b]], [[10e04b30f570]]
- no partial `changeset.json` is written. — [[249cd37778e3]], [[c3505d7908b7]], [[6de6fa940292]]

### Kind and layer from the profile

- [[eb406756cf44]]
- **Exercised together**: changeset builder, topological sorter, the profile. — [[57deb589e08f]], [[fdf761c0c788]], [[431df0828490]], [[eb406756cf44]], [[c935d2e70521]], [[6042c5261bb0]]
- under the default profile, every op's `spec_node_kind` is one of the default vocabulary, and the layers run data_flow, component, test_section. — [[431df0828490]], [[12ecc2485c89]], [[36ce51fc5717]], [[50a6d061241d]]
- under the extended profile, `Build()` succeeds: the `endpoint` create is emitted with `spec_node_kind: "endpoint"`, last among the non-cleanup creates, its deps naming every test_section create as `ref:op`. — [[48567ebfba41]], [[57deb589e08f]], [[40200b2924a7]]
- under the extended profile with `endpoint` struck from the list but the create still in the batch, `Build()` returns an error naming the kind and writes no changeset. — [[01a56ae34889]], [[a706d16040c6]], [[8eb6a957815c]], [[33200ffc645a]], [[249cd37778e3]]

## Edge Cases

- Build an empty action batch and assert the changeset holds only the proposal epic op when the fold pairs no epic, and an empty op list when it does. — [[b9ea0b55f0d4]], [[abc3289a64de]], [[f711cad68d81]]
- Build a batch with only closes, no creates. — [[29f0ff006d6f]]
- Give [[1e36d0b8e057]] a spec_node_id that is both a finished task in the fold and a fresh create in the same batch, and assert `ref:op`. — [[d5a14d633be9]], [[480e65455489]]
