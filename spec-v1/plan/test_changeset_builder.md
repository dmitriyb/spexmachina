# Changeset builder tests

## Setup

- [[b31a223bb8bb]]
- [[1c3fb2d6e439]]
- [[0e2edb7cc667]]
- [[90726140cc00]]
- [[3f035f773c4e]]
- [[56aa1ffeb288]]
- [[2a88936cff6b]]
- [[d4e3a884943d]]
- [[df831acfbc84]]

## Scenarios

### Canonical schema and field order

- [[9468bad3c316]]
- [[56ab05026b11]]
- [[b0d1e12778ee]]
- [[1c967b5dd260]]
- Build a changeset from a single-create action batch with the fixed `--git-head` SHA and the default profile's plan-relevant list, and read `version` at the top of the output and `git_head`. — [[283886bf2b34]]
- Read the order of the fields on every op of that changeset. — [[33e23b0e436b]]
- Look for a `spec_hash` key in the JSON of the single create. — [[56ab05026b11]]
- Read the field order again over a batch with one create, one retarget and one close, and compare the places of `deps` and `target` in the retarget, because a retarget is where an order per kind would show itself. — [[33e23b0e436b]]
- Read the key names of each ref object on the wire, of an op ref and of a task ref, and look for any further key on a ref, such as a `type` key, which would be a v3 shape leaking through. — [[647d8d77b349]]
- Build twice from the same inputs and compare the bytes of the two outputs. — [[0e4cf248432e]], [[91e44164d4be]]

### Proposal epic as parent

- [[b66272a58085]]
- In every case of this scenario, build an action batch with one proposal, one component create and one `data_flow` create, and vary the fold's epic pairing and the proposal's registration. — [[db3dbdf7e188]]
- With a registration that carries the proposal's `registered` event, `eid: "<reg-head>:<slug>"`, and a fold that pairs no epic task with that event, read the `type`, the `spec_node_kind` and the `idempotency.label` of the first op, and the `parent` of the two creates that follow. — [[a9fc14dbd10a]], [[0cb4d1c400cc]], [[1b6cc234ac9d]], [[b66272a58085]], [[ec7d4a665425]], [[647d8d77b349]]
- With a fold that already pairs an epic task with the registered event, look for an epic create and read every create's `parent`. — [[c344c64fb85f]], [[647d8d77b349]]
- With a fold that pairs an epic task and no registration at all, the shape of a legacy epic, read every create's `parent` and check whether an error is raised. — [[404bced9bff9]], [[c344c64fb85f]], [[e7cf42d6887c]], [[647d8d77b349]]
- With no epic pairing in the fold and no registration for the proposal, read what `Builder.Build()` returns. — [[9f0b73b67e1e]]
- Assert the first and the last of these cases as a pair, because they share an empty fold and differ only in the registration. — [[404bced9bff9]], [[ecf55e60c1a5]]

### In-batch dep chain

- Build a batch of three new components A, B and C, where B uses A and C uses B, each with its [[bf846c9f1f6b]] collected, and compare the `deps` of the creates with an empty list for A, `[{"ref":"op","op_id":"<A op>"}]` for B and `[{"ref":"op","op_id":"<B op>"}]` for C. The batch holds components only, so no layer edge joins the creates beside the spec graph's own deps. — [[5db3235c0c39]], [[b50ba6560e08]], [[b9bc9617fd5b]]

### Layer edges in the profile's order

- [[b9bc9617fd5b]]
- Under the default profile, build a batch of the proposal epic create, two `data_flow` creates F1 and F2, named in their lexical order, three component creates A, B and C, where B uses A and only A appears in the `uses` of F1, and one multi-component `test_section` create T that describes B, and compare the file order with the sequence epic, F1, F2, A, B, C, T. — [[0cb4d1c400cc]], [[a2e8e2a28706]], [[9fd7d7a854d0]]
- Read the `deps` of F1 and F2 for any entry at all. — [[b9bc9617fd5b]]
- Compare the `deps` of A, B and C with the exact lists: `[{"ref":"op","op_id":"<F1>"}, {"ref":"op","op_id":"<F2>"}]` for A, F1, F2, A for B, and F1, F2 for C; in A's list count the entries for F1, which the add-on and the layer edge both name. — [[cefc7239381c]], [[638c770892d2]], [[ce86aa05f6c9]]
- Look in the `deps` of T, which describes B, for a `ref:op` to each of A, B, C, F1 and F2. — [[cefc7239381c]]
- Rerun with F1 and F2 removed from the batch, and read the `deps` of A, B, C and T once more. — [[cefc7239381c]], [[b9bc9617fd5b]]
- Rerun under a profile whose plan-relevant list reads `component, data_flow, test_section`, so that A, which the add-on makes depend on F1, sits in an earlier layer than F1, and read the error of `Build()` for the names A and F1. — [[f044f14d66a7]]

### Live-task dep

- Build a new component X that uses an existing component Y, whose fold entry pairs it with a task that the task-state artifact lists as `open`, and read the one ref in the `deps` of X's create, its `task_id` against `<Y's task>`; repeat with the task listed as `in_progress` and compare the two refs. — [[5db3235c0c39]], [[647d8d77b349]]

### Finished-task dep

- Build a new component X that uses Y, whose fold entry pairs it with a task that the task-state artifact does not list, with no `task_closed` line for the task in the fixture's [[c2674677ac57]], and read the `deps` of X. — [[5db3235c0c39]]

### Unresolvable dep

- Build a new component X that uses a spec node Z with no in-batch op and no fold entry, and read the error of `Builder.Build()` for the name of Z. — [[5db3235c0c39]], [[647d8d77b349]]

### Retarget op shape

- Build a retarget action for component X, whose open task is `spexmachina-hun` and whose recomputed [[bf846c9f1f6b]] name one in-batch create and one live task that the fold pairs, and read the op's `type`, its `spec_node_id` and `spec_hash` against the two hashes of X, the shapes of its two `deps`, its `target` and its `labels`. — [[935f6a6b8cbe]], [[4f448db0f150]], [[5db3235c0c39]]
- Look in the same op for the fields `idempotency` and `body`. — [[983742851c6c]], [[3df35167b575]]
- Build a batch of only retargets with a fold that already pairs an epic, and look for a close op and for an epic op. — [[d26dfe3a8733]], [[c344c64fb85f]]

### Absorbed array

- Build with one composed absorbed entry for node N, with the reason R, alongside an unrelated action batch that holds no action for N, and look in `ops` for an op that names N. — [[c02a5ef417fc]], [[542e14de5ce0]]
- Compare N's entry in the `absorbed` array, the reason R included, verbatim with the entry that was given, and read the order of its fields. — [[383d8eb257ab]], [[542e14de5ce0]], [[9468bad3c316]]
- Build twice with no absorbed entries, read whether the `absorbed` key is an empty array or omitted, asserting whichever the canonical form fixes, and compare the bytes of the two outputs. — [[283886bf2b34]], [[0e4cf248432e]]

### Priority propagation

- In every case of this scenario, build create actions for components whose `implements` edges reach the module requirements that the case names; first, for a component that implements two module requirements whose project requirements have the priorities `2` and `1`, read the create op's `priority` against `1`. — [[806f87442fcb]], [[15b65957eb8c]]
- For the case in which no entry is reachable, build a component that implements a module requirement with no priority chain, no `preq_id` being found upstream, and read the `priority` against the documented fallback, `plan.FallbackPriority`. — [[da181f286870]]
- Build a component that implements three requirements, one of them broken, its `preq_id` naming no project requirement, and the other two resolving to `2` and `4`, and read the `priority` against `2`. — [[da181f286870]], [[806f87442fcb]]

### Modified node's create without lineage

- [[d0b425d5c9f2]]
- Build from the plain create that [[8aa1ab5ac102]] emitted for a modified component Q, whose fold pairing names the task `spexmachina-abc`, absent from the task-state artifact, and look for any close op in the changeset and for `spexmachina-abc` anywhere in the document. — [[aa4b018d0474]], [[c89dc67446d2]]
- Read the `deps` of Q's create against what Q's spec-graph edges resolve to, and look there for a `{"ref":"task","task_id":"spexmachina-abc"}` entry, typed or otherwise. — [[c89dc67446d2]]
- Build with an empty fold as well as with a populated one, with nothing in the fixture seeded for it, and read the `idempotency.label` of Q's create in both builds. — [[d0b425d5c9f2]], [[ec7d4a665425]], [[6e9e4caa9c42]]
- Rerun the fixture with the pairing's task listed as `open`, count the retarget ops, and look for a close op and for a lineage dep. — [[d26dfe3a8733]], [[c89dc67446d2]]

### Cleanup create

- [[478bff2ac06b]]
- Build from an action with the reason `Code cleanup: m/X` and the spec node id `abc123def456`, from a removed node whose task the task-state artifact does not list, and read the `spec_node_kind` and the `title` of the resulting create op. — [[ab2daa30e37d]], [[58974435ddeb]]
- Read the `deps` of the cleanup op in a batch that holds this one cleanup action and nothing else, so that the fixture has nothing else for the layer edges to name; the scenario of the cleanup layer covers those edges. — [[807810d95869]], [[c89dc67446d2]], [[7089bb4610bb]]
- Look for a `labels` key on the cleanup op, and anywhere in the changeset for a close op that names the removed node. — [[4f448db0f150]], [[af4643f53f57]]
- Read the `idempotency.label` of the cleanup op. — [[a1cac7fb539b]], [[6e9e4caa9c42]]
- Read the `priority` of the cleanup op against `plan.FallbackPriority`. — [[807810d95869]]

### Cleanup layer

- Build a batch of the proposal epic create, two component creates, one multi-component `test_section` create T, one retarget of the open task `spexmachina-hun` and two cleanup actions, `Code cleanup: m/X` and `Code cleanup: m/Y`, and read the place of the two cleanup ops among the creates and their order. — [[0cb4d1c400cc]], [[9fd7d7a854d0]]
- Read the `deps` of each cleanup against exactly `[{"ref":"op","op_id":"<T>"}, {"ref":"task","task_id":"spexmachina-hun"}]`; in this batch the `test_section` layer alone stands directly before the cleanups, and the components are two layers back. — [[cefc7239381c]], [[0612ae94e66d]], [[807810d95869]]
- Look in the `deps` of each cleanup for the other one: neither names the other, because cleanups delete independently. — [[807810d95869]]
- Rerun with T removed, which leaves the `test_section` layer empty, and read which creates the `deps` of each cleanup now name. — [[cefc7239381c]], [[807810d95869]]

### Cleanup create for a prior-batch removal

- [[a6afe491e246]]
- Build with a [[c2674677ac57]] whose latest change event for the node is a `removed` event with the eid `E1`, from an earlier run whose cleanup errored, and with a batch that carries the cleanup create again, and read the eid in the cleanup op's `idempotency.label`. — [[a1cac7fb539b]], [[a6afe491e246]]
- Look in the `deps` of this cleanup op, which is the whole batch, for the finished task and for any other entry, and read its `priority` against `plan.FallbackPriority`. — [[c89dc67446d2]], [[807810d95869]]
- Vary the fixture so that the `removed` event `E1` is followed by an `added` event, the node having been re-added and now being removed a second time, and compare the eid in the label with `E1` and with `<git_head>:<op_id>` of this op. — [[a1cac7fb539b]]

### Op ids across a batch of every kind

- Build one batch that carries together a component create and a `data_flow` create, one cleanup create for a removed node whose task is finished, one retarget, and two closes, a removal close for a node whose task is open and a fold-back close on a live `test_section`, and read the `op_id` of every op, that of the proposal epic included when one is emitted. — [[0ea6e6590804]]
- Look for two op ids of the batch that collide. — [[93720ba05b22]]
- Read the file order of the creates, the retargets and the closes, and the layers among the creates. — [[6bbf642238c6]], [[0cb4d1c400cc]]
- Add a second component create to the batch, rebuild, and compare the `op_id` of every op already present byte for byte. — [[f91f8031aa75]], [[e742bb86e378]]
- Compare the op id embedded in the cleanup create's `idempotency.label` with the cleanup op's own `op_id` as read out of the emitted document, and look for a close op's id in every label of the document. — [[a1cac7fb539b]], [[759177a526f9]]

### Byte-identical output across runs

- Run [[b5bbdc05f7ef]], [[659abe167891]], [[6efd7f8ebdb2]] and [[4c1146bb7287]] together, the builder twice in two separate processes, on an identical action batch of several creates with at least one in-batch dep, one live-task dep and one retarget, an identical [[c2674677ac57]], an identical spec graph and an identical `--git-head`, and compare the SHA-256 of the first and the second `changeset.json`; a single byte of difference would indicate leaked nondeterminism, such as map iteration, an unordered set or a time-based field. — [[0e4cf248432e]], [[91e44164d4be]]
- Read the `idempotency.label` of each create, the node-bearing creates' and the epic's, and the entry in the retarget's `labels`. — [[ec7d4a665425]], [[d0b425d5c9f2]], [[6e9e4caa9c42]], [[b66272a58085]], [[4f448db0f150]]
- Read the ref shape in each op's `deps`, and check the order of the ops for topological validity and for the lexical tiebreak. — [[5db3235c0c39]], [[f5a28ea488e3]], [[9fd7d7a854d0]]

### Dep classification round trip

- Send through `Builder.Build()` an action batch of several creates whose deps exercise both live code paths, in-batch (`ref:op`) and live-task (`ref:task`), plus one dep constructed to be unresolvable, read the error for the `spec_node_id` of that dep, and look for a partial changeset. — [[5db3235c0c39]], [[b714b9e1f39e]]
- Remove the unresolvable dep, build again, read the `deps` array of the dependent create for exactly the two ref shapes and the fields of each, and look for a shape that was flattened or coerced; compare the places of the in-batch predecessor op and its dependent in the changeset. — [[647d8d77b349]], [[f5a28ea488e3]]

### Cycle detection

- Build an action batch with an in-batch dep cycle, fabricated for the test, in which the [[bf846c9f1f6b]] of A include B and those of B include A, both deps being ones that [[b5bbdc05f7ef]] classifies as `ref:op`; read the error of `Builder.Build()`, and look for a partial `changeset.json`. — [[48f83a954832]], [[f051bfdff889]], [[b714b9e1f39e]]

### Kind and layer from the profile

- Build an action batch with one create per plan-relevant node type under the default profile, and read every op's `spec_node_kind` against the default vocabulary and the order of the layers. — [[1b6cc234ac9d]], [[0cb4d1c400cc]], [[a2e8e2a28706]]
- Build the batch once more under a profile that declares an additional plan-relevant `endpoint` type, appended to its list, with one `endpoint` create in the batch, and rerun the batch of the scenario on the layer edges in the profile's order under such a profile, with one `endpoint` create E in it; for both batches read whether `Build()` succeeds, the `spec_node_kind` of the `endpoint` create against `"endpoint"`, its place among the non-cleanup creates, and its deps for every `test_section` create, which in the second batch is T, as `ref:op`. — [[78f75e33d230]], [[a242a9cb88aa]], [[0cb4d1c400cc]], [[cefc7239381c]]
- Strike `endpoint` from the list of the extended profile and keep the `endpoint` create, in this batch and in the batch of the scenario on the layer edges in the profile's order; read the error of `Build()` for the kind, and for this batch look for a written changeset. — [[79f9a2c71dee]], [[b714b9e1f39e]]

## Edge Cases

- Build an empty action batch and read the op list of the changeset. — [[1a3f370ca6d7]], [[a9fc14dbd10a]], [[c344c64fb85f]]
- Build a batch with only closes and no creates: no parent or dep resolution is needed. — [[05c3a4a6bb76]]
- Build with [[bf846c9f1f6b]] that hold a spec node id which is both a finished task in the fold and a fresh create in the same batch, and read the shape of the ref. — [[5db3235c0c39]]
