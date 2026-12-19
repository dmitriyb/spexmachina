# Authoring flow

## Data Shapes

- [[8224908ce38a]]

## Steps

- [[e3b2b7a798e5]]
- [[a6644cb933dd]]
- [[0a51f14c53d3]]

### The steps

- **0. Migrate, adopters only.** A spec from an earlier format version goes through [[b9b80a158949]] before anything else: the rename, the removal of undeclared arrays, the version stamp. Its output is a tree the validator accepts as far as format age goes, plus the orphaned files by path. A current spec skips this step by running it: the command reports the spec current and writes nothing. — [[f890a822527b]], [[3a1842e4bed0]], [[0e4cae84f478]], [[3fafc3bb9509]], [[fac1acbdbf0d]], [[ae00e0b4da53]], [[2aad91715d52]], [[f7df66d9ba09]]
- **1–2. Read the profile.** The agent reads the proposal, then runs spex profile show. [[62468f3bab3c]] hands back the resolved profile as one JSON document: the types, fields and chains and each content-bearing type's conventions. This is the only place a skill learns a type's name from. — [[a6644cb933dd]], [[026efdba53c9]], [[d7728bdb2455]], [[10c6b35ec5ec]], [[fe10bb53513b]], [[49762a15df13]]
- **3. Declare nodes.** Each node in the proposal's impact table becomes one [[e4ce2bde9c43]], and [[1f9fec7c42f6]] hands the values its caller names to node editor, which decides file, array, id and content path from the profile; a unit's add carries its kind, owner and text instead. A changed value on a node that exists — a requirement's description, a priority, a pending mark removed — is a spex node set to the same worker, whose report carries what the change obliges at this step rather than at step 7. A retired node is a spex node remove; a renamed one goes to node renamer as one transaction and comes back with a retired name for the vocabulary sweep. — [[0de0aac882d6]], [[b46e7b9f1107]], [[8fc4c4cf460a]], [[9ae7bc083ac1]], [[2ba2d9adcab2]], [[1fc744f3facc]], [[0e145f35de3d]], [[6b7687c3b3d8]], [[c7e3ef4acb6a]], [[97c65bd4074c]], [[3d8d27f95583]], [[cfd497568ace]], [[1cd3f7172325]]
- **4. Wire edges.** Each reference field entry is one edge add through edge editor (spex edge add), refused when it would make a cycle-checked field cyclic. — [[a1e3e16e6128]], [[c1dcccbdde38]], [[a6a2d6643fc1]], [[1a60e64b702b]], [[eec1498d8587]]
- **5. Scaffold leaves.** Every content-bearing node added in step 3 already has its skeleton from [[b1a81efbd240]]; a node whose leaf was deleted, or an adopter's node that never had one, gets it from spex leaf scaffold. The skeleton carries the profile's headings and one placeholder link per owed edge, or the headings alone for an ordered type in a module that carries a units file. — [[5626ae2c794a]], [[5c7093fbc289]], [[8a6bb9655856]], [[3a4b2e7e77c4]], [[27e4ee8dfc3d]]
- **Every write, steps 0 and 3 to 5.** The worker applies the change to an in-memory copy and hands the before-and-after pair to [[b9e7b96f6aa7]], which runs the validator's checkers over the after-state. The reporter either refuses, with nothing on disk, or accepts and returns the leaves the change now obliges, after which the worker writes its after-state to disk. AuthorCommands prints the report; the agent reads the fix or the obligations and issues the next command. — [[4c4e371e2b65]], [[eced39987bed]], [[36f1d900d907]], [[c2bf89a34706]], [[fbe7b172420e]], [[fb0ec042b15b]], [[3fa92d26022a]], [[6b7687c3b3d8]], [[059a82f0fad5]], [[56ee888cef95]]
- **6. Write prose.** The agent writes into the scaffolded leaves by hand, replacing each placeholder link and filling the declared sections. In a module that carries a units file it adds each statement as a unit with [[e4ce2bde9c43]], which writes the leaf item, and writes by hand only steps and subheadings. — [[e14b0d2fa7cf]], [[da595dc9fe70]], [[0489cd744f2b]]
- **7–8. Validate and loop.** spex validate over the tree. It can find only what the prose step or an open obligation left; each finding becomes the next command, until the report is green and `spex diff` reports `errors: []`. — [[fa96d1e8c822]], [[18a461209115]]
- [[e2cb8b5c2786]]
- [[2b7d98d54768]]
- [[25eb70c9108e]]
- [[ca75bf7ac8e6]]
- [[5ee3c78197a8]]
- [[88f1aeb02776]]
- [[8d665c260787]]
- [[8d7b259f723e]]
- [[c9713ac2a76e]]
- [[30c5f075e0d7]]
- [[db4d165b2c05]]
- [[4bfcf38eb2b2]]
- [[238bca8a43bf]]
- [[3e1b44f1e3cc]]

### Error paths

- [[4027cb8d7c04]]
- [[2383c8e91339]]
- [[8c0e52ae58b8]]
- [[1aadbc081add]]
- [[40d979305f97]]
- [[009e7b75adeb]]
- [[3b89fa606202]]
- [[a88ef9c45759]]
- [[f39f0ea03710]]
