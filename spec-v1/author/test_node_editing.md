# Node editing tests

## Setup

- [[66a4f8062d3a]]
- [[aa0d463fed35]]
- [[0386fef87232]]
- [[cf1e2e3ff421]]
- [[009e7b75adeb]]
- [[e0f021c4fbee]]
- [[4027cb8d7c04]]
- [[3fa92d26022a]]
- [[fb0ec042b15b]]
- [[f1f9cab15a3e]]
- [[8d665c260787]]
- [[424df36c73ba]]
- [[8a7baf7f18ac]]
- [[a4873a92517d]]
- [[4cfada821dd9]]
- [[0f2b82f5ec6e]]
- [[c481c81050ec]]
- [[a9e699e02ca4]]
- [[74d09b606c1f]]
- [[c7fa162e610c]]
- [[cd03a7f3e4b3]]
- [[464bef8e6075]]
- [[2e57f927c83c]]
- [[4d00486283d1]]
- [[a6e2f2481370]]
- [[c32895f74d2f]]
- [[2145a8c7d02b]]
- [[e747e9d6f622]]
- [[7ac2d40173c5]]
- [[8178a9fa3db1]]
- [[360cd3a50ffe]]
- [[af8a05dbbff0]]
- [[6df1376a8e7e]]
- [[45627fa4c1b9]]
- [[e719c8062f54]]
- [[181392b73d1d]]
- [[a817d107a546]]
- [[9818e6ff8c8f]]
- [[8282e1a8cec4]]

## Scenarios

### N1: Placement under the plural key, id derivation and leaf scaffolding

- [[7b3e2b6b18b3]]
- [[ca75bf7ac8e6]]
- [[5626ae2c794a]]
- **When** `spex node add` is run with type `component`, module `alpha` and name `Widget`. — [[7b3e2b6b18b3]], [[ca75bf7ac8e6]], [[5626ae2c794a]], [[d996db58603e]], [[30c5f075e0d7]], [[8f9720237856]]
- **Then** exit 0. `alpha/module.json` carries a new entry in `components` whose `id` equals what `spex hash-id --type component --module alpha --name Widget` prints and whose `content` is `arch_widget.md`; that file exists and opens with the heading `# Widget`. `spex validate` reports the one error an undescribed component earns under the default profile's coverage chain — `test_coverage` for `Widget`, since T1 describes Comp1 and Comp2 only — and the command's stdout carried that finding under `obligations`, not as a refusal. `spex diff --json` reports exactly one `added` change of node type `component` plus the `meta` change of module `alpha`, and its `errors` array holds the meta-obligation entries for Comp1 and Comp2 — the entries the command printed under `obligations` beside the coverage finding. — [[7b3e2b6b18b3]], [[ca75bf7ac8e6]], [[d996db58603e]], [[8a7baf7f18ac]], [[30c5f075e0d7]], [[8f9720237856]], [[a4873a92517d]]

### N2: A project requirement in `project.json`

- [[6aa25eb1d99c]]
- **When** `spex node add` is run with type `requirement`, no module, name `New rule`, type field `functional` and priority `2`. — [[6aa25eb1d99c]]
- **Then** exit 0. `project.json` gains the entry under `requirements` with the derived id; no `module.json` changed. `spex validate` reports the one error a new project requirement earns — that nothing derives from it — and the command's stdout carried the same finding under `obligations` before the write, not as a refusal. — [[6aa25eb1d99c]], [[8a7baf7f18ac]], [[30c5f075e0d7]]

### N3: Module registration

- [[73eac579de94]]
- **When** `spex node add` is run with type `module` and name `beta`. — [[73eac579de94]], [[71d7f0845926]], [[f393c8187577]]
- **Then** exit 0. `project.json`'s `modules` gains an entry with `name` and `path` `beta` and the derived module id; `tmp/spec/beta/module.json` exists, declares `name: "beta"` and nothing else; `spex validate` is green, and `spex render --format json --slim` lists `beta` among the modules. — [[73eac579de94]], [[71d7f0845926]], [[f393c8187577]]

### N4: An undeclared type's refusal and types read from the profile

- [[31b279832d56]]
- [[9ae7bc083ac1]]
- **When** `spex node add` is run with type `impl_section`, module `alpha` and name `Anything`. — [[31b279832d56]], [[9ae7bc083ac1]], [[4223fec89ce0]]
- **Then** non-zero exit, no file changed, and the error's `fix` lists the types the default profile declares — `requirement`, `component`, `data_flow`, `test_section`, `api`, `claim` — and `module`. The message names the type as undeclared, and the same run over a fixture carrying a `spec/profile.json` that declares `impl_section` succeeds. — [[4027cb8d7c04]], [[31b279832d56]], [[4223fec89ce0]]

### N5: A name the tokenizer would not reproduce

- [[a59e629e7499]]
- **When** `spex node add` is run with type `api`, module `alpha`, name `demo run [--json]`. — [[a59e629e7499]]
- **Then** non-zero exit, no file changed, and the `fix` shows `demo run --json` as the form to declare. [[424df36c73ba]]: the same entry written by hand fails `spex validate` with the same message. — [[4027cb8d7c04]], [[a59e629e7499]], [[424df36c73ba]], [[8d665c260787]]

### N6: A referenced node's removal refused and every site listed

- [[3e341cb99de4]]
- [[2de2dd1673a3]]
- **When** `spex node remove` is run with Comp1's id. — [[3e341cb99de4]], [[2de2dd1673a3]], [[c1bdd5901d26]]
- **Then** non-zero exit and no file changed. The error lists every inbound reference: Comp2's `uses`, T1's `describes` and the api's `provided_by` by file and field, and the links in `arch_comp2.md` and `test_t1.md` by file and line. The `fix` names `--force` and pairs each of the three reference field entries with the spex edge remove invocation that would retarget it. — [[4027cb8d7c04]], [[2de2dd1673a3]], [[c1bdd5901d26]]

### N7: A forced removal, its entry deleted and its content file deleted

- [[8ab49fd3112b]]
- [[35ce913d8343]]
- [[b062942c9465]]
- **When** `spex node remove` is run with Comp1's id and `--force`. — [[8ab49fd3112b]], [[35ce913d8343]], [[b062942c9465]], [[cf9662284588]], [[1b5c8384e658]]
- **Then** exit 0. Comp1's entry and `arch_comp1.md` are gone; the same inbound references N6 listed are printed as dangling, and `spex validate` now reports each of them — `id` errors for the arrays, `link` errors for the leaves — and the `requirement_coverage` error for R1, which Comp1 alone implemented; that is exactly the list the command printed. `spex diff --json` reports one `removed` component. Whether a `surviving_name` error fires for the display text of the dangling links in `arch_comp2.md` and `test_t1.md` is the sweep's rule and is not asserted here, as in N8; a variant of the fixture whose `arch_comp2.md` also mentions `Comp1` in plain prose before the removal gets the surviving_name error for that line. — [[8ab49fd3112b]], [[cf9662284588]], [[1b5c8384e658]]

### N8: A rename's new id, every reference repointed, the content file moved and its shape in spex diff

- [[7423528ae697]]
- [[6ab6aefb32f3]]
- [[6b9acb00b839]]
- [[bd90ea4d8aac]]
- **When** `spex node rename` is run with Comp1's id and the new name `Core`. — [[7423528ae697]], [[6ab6aefb32f3]], [[6b9acb00b839]], [[bd90ea4d8aac]], [[1cd3f7172325]]
- **Then** exit 0. `alpha/module.json` carries `Core` with the id `spex hash-id --type component --module alpha --name Core` prints; Comp2's `uses`, T1's `describes` and the api's `provided_by` carry the new id; `arch_comp2.md` and `test_t1.md` link the new id with their display text unchanged; `arch_core.md` exists with `arch_comp1.md`'s content and `arch_comp1.md` is gone. Stdout names `Comp1` as the retired name. `spex validate` reports no error besides any `surviving_name` error for the mentions of `Comp1` the fixture's prose still carries, which is the sweep's rule and is not asserted here; `spex diff --json` reports one `removed` and one `added` component and nothing dangling. — [[ca75bf7ac8e6]], [[1cd3f7172325]], [[1b5c8384e658]], [[cf9662284588]], [[bd90ea4d8aac]]

### N9: An undeclared edge field and a target type the field does not permit

- [[84233649342d]]
- [[e78e58eff4c5]]
- **When** `spex edge add` is run with source Comp2, field `describes`, target Comp1. — [[84233649342d]], [[e78e58eff4c5]]
- **Then** non-zero exit and no file changed: the profile declares `describes` on `test_section`, not on `component`, and the `fix` lists the reference fields the profile does declare on `component` — `implements` and `uses`. A second run with field `uses` and target R1 is refused likewise, the `fix` naming `component` as the only target type `uses` permits. — [[4027cb8d7c04]], [[84233649342d]], [[e78e58eff4c5]]

### N10: A cycle's refusal

- [[eec1498d8587]]
- **When** `spex edge add` is run with source Comp1, field `uses`, target Comp2. — [[eec1498d8587]]
- **Then** non-zero exit, no file changed, and the refusal is the validator's `dag` error naming the cycle. [[424df36c73ba]]: the same entry written by hand fails `spex validate` with the same `dag` message. — [[4027cb8d7c04]], [[3fa92d26022a]], [[8d665c260787]], [[eec1498d8587]], [[424df36c73ba]]

### N11: An existing edge entry and an edge removal's obligations

- [[054d8bd40dbe]]
- [[4b1afaacf488]]
- **When** `spex edge add` is run with source Comp2, field `uses`, target Comp1, and then `spex edge remove` with the same three values. — [[054d8bd40dbe]], [[4b1afaacf488]], [[14e7b2f19bf4]]
- **Then** the add exits 0, prints that the entry already exists, and leaves the tree byte-identical; the remove exits 0, drops the entry, and `spex diff --json` against the snapshot reports the `meta` change of `alpha` with the meta obligations on Comp1 and Comp2 — printed by the remove under `obligations` before it wrote. — [[14e7b2f19bf4]], [[a4873a92517d]]

### N16: A description change's obligations and no whole-module obligation beside a changed requirement

- [[6b7687c3b3d8]]
- [[a76cd0805988]]
- **When** `spex node set` is run with R1's id and `--field description=<new text>`. — [[6b7687c3b3d8]], [[a76cd0805988]]
- **Then** exit 0. `alpha/module.json` carries the new description on R1 and every other field of the entry as it was; no other file changed. The write report's `obligations` holds exactly one entry, of type `incomplete_change` with `path` R1's id and `related` naming Comp1 alone, and no meta obligation for Comp2. `spex diff --json` against the snapshot reports R1 as `modified` beside the `meta` change of `alpha`, and its `errors` array holds that same single entry. [[424df36c73ba]] in its accepting direction: the same description written by hand into a copy's `module.json` gives `spex diff --json` the same entry. — [[6b7687c3b3d8]], [[a4873a92517d]], [[424df36c73ba]], [[8a7baf7f18ac]]

### N17: An integer field set, the walk down from a project requirement and a value of the wrong kind

- [[ea99f8b8e858]]
- [[445f7296c382]]
- [[1a25a4451725]]
- **When** `spex node set` is run with P1's id and `--field priority=2`. — [[ea99f8b8e858]], [[445f7296c382]], [[1a25a4451725]], [[f73b0f244590]], [[f5dbc7de5839]]
- **Then** exit 0. `project.json` carries `priority` `2` on P1 as a number, not a string; no `module.json` changed. `obligations` holds, through R1, which derives from P1, one `incomplete_change` entry with `path` P1's id and `related` naming Comp1 — and `spex diff --json` against the snapshot reports P1 as `modified` with the same entry. `--unset priority` on P1 is refused with the tree unchanged, the error carrying the validator's id entry for a project requirement missing its priority. A second run with `--field priority=five` is refused with the tree unchanged: the error document carries the validator's `schema` entry for P1's `priority`, its `fix` naming the field as an integer in the range `0` to `4`. A run over R1 with `--field type=optional` is refused likewise, the `fix` listing `functional` and `non_functional`. [[424df36c73ba]]: the hand copy with `"priority": "five"` fails `spex validate` with the same `schema` entry. — [[a4873a92517d]], [[f73b0f244590]], [[f5dbc7de5839]], [[1a25a4451725]], [[424df36c73ba]], [[8d665c260787]]

### N18: An unhashed field's change, the envelope's meta leaf and an absent field's unset

- [[de80e21d4335]]
- [[b32cfc7dbf0a]]
- [[af3ae44dd0c6]]
- **When** `spex node set` is run with P2's id and `--unset derivation`. — [[de80e21d4335]], [[b32cfc7dbf0a]], [[af3ae44dd0c6]]
- **Then** exit 0. P2's entry in `project.json` no longer carries `derivation` and every other field of it is unchanged; `obligations` is empty, the default profile declaring `derivation` unhashed. `spex validate` is green with no note. `spex diff --json` against the snapshot reports exactly one change, the `meta/project` envelope leaf, and `errors: []`. A second `--unset derivation` on P2 exits 0, prints that the field is absent, and leaves the tree byte-identical. — [[de80e21d4335]], [[f393c8187577]], [[b32cfc7dbf0a]], [[af3ae44dd0c6]]

### N22: A unit appended, its drawn token and its unit item

- [[e2cb8b5c2786]]
- [[22d858539ba4]]
- [[0489cd744f2b]]
- **When** `spex node add --type claim` is run with owner Comp1, kind `statement` and a text; then again with owner Comp1 and the first new unit's item named as the one to insert after. — [[e2cb8b5c2786]], [[22d858539ba4]], [[0489cd744f2b]]
- **Then** each run exits 0 and appends one unit to `alpha/claims.json`, whose `name` is 12 lowercase hex characters and whose `id` equals what `spex hash-id --type claim --module alpha --name <that token>` prints; `arch_comp1.md` gains exactly one unit item, a list line holding only a link to the new unit, per run — the first at the end of the leaf, the second directly after the first — and no other line of any file changes. `spex validate` is green, and `spex diff --json` reports the two units added and Comp1's leaf modified, with an empty errors array. — [[e2cb8b5c2786]], [[22d858539ba4]], [[ca75bf7ac8e6]], [[0489cd744f2b]], [[f393c8187577]]

### N23: A linked unit's removal, a unit's text set and a unit's leaf line removed

- [[97a02e5f01d2]]
- [[7173b51c9ba5]]
- [[dcf1d3121f2c]]
- **When** `spex node remove` is run with the first new unit's id; then `spex node rename` with the same id and any name; then `spex node set` with the same id and a new `text`. — [[97a02e5f01d2]], [[7173b51c9ba5]], [[dcf1d3121f2c]], [[00f590f6aa7a]]
- **Then** the removal is refused with the tree untouched, naming `test_t1.md` and the line that lists the unit, the fix being to remove that item first; the rename is refused with the tree untouched, the fix saying a unit's name is a drawn token and its text is edited with `spex node set`; the set exits 0, rewrites only the unit's `text`, and keeps its id. Once T1's item is removed, the removal exits 0 and deletes the unit's entry and its line in `arch_comp1.md`, and nothing else. — [[97a02e5f01d2]], [[2de2dd1673a3]], [[7173b51c9ba5]], [[00f590f6aa7a]], [[35ce913d8343]], [[dcf1d3121f2c]]

### N24: A unit's owner field, a first unit's units file and unit owners rewritten by a rename

- [[bd343c3ee3c3]]
- [[34b4d8e7bf64]]
- [[c2f77ce70dc2]]
- **When** `spex edge add` is run with the first new unit's id, field `owner` and Comp2's id; then, over the copy, `spex node add --type claim` with owner Comp1, and again with the project as owner; then, over the N22 tree, `spex node remove` with Comp1's id; then `spex node rename` with Comp1's id and the new name `Core`. — [[bd343c3ee3c3]], [[34b4d8e7bf64]], [[c2f77ce70dc2]]
- **Then** the edge add is refused with the tree untouched, the fix naming adding a unit under Comp2 and removing this one; each unit add over the copy is refused with the tree untouched and no units file created — neither in `alpha` nor beside `project.json` — the fix naming the module's migration first, and for the project owner writing the project's units file first; the removal is refused, listing each unit Comp1 owns by `alpha/claims.json` beside the inbound references; the rename exits 0, and every unit that named Comp1 as `owner` names the new id, with `spex validate` green. — [[bd343c3ee3c3]], [[34b4d8e7bf64]], [[2de2dd1673a3]], [[c2f77ce70dc2]]

### N25: A module's description set in both places and other module fields refused

- [[43a7aef727de]]
- [[b255546912a7]]
- **When** `spex node set` is run with `alpha`'s module id and a new `description`; then with the same id and `--field path=beta`; then with the same id and `--unset description`. — [[43a7aef727de]], [[b255546912a7]], [[54a58fe2e98b]]
- **Then** the first exits 0 and both `project.json`'s `alpha` entry and `alpha/module.json` carry the new description, byte-identical, with no other field of either file changed; its report lists the meta obligations `spex diff --json` then reports. The second and third are refused with the tree untouched, the fix naming the hand edit. — [[43a7aef727de]], [[54a58fe2e98b]], [[6b7687c3b3d8]], [[14e7b2f19bf4]], [[a4873a92517d]], [[b255546912a7]]

## Edge Cases

### N12: A cross-module target on a module-local field

- [[eeabb1c60ea9]]
- **When** `spex edge add` is run with source `alpha`'s api `demo run`, field `provided_by`, target `Other`. — [[eeabb1c60ea9]]
- **Then** non-zero exit and no file changed; the error is the validator's `provided_by is module-local` message, and the `fix` names the components of `alpha` as the permissible targets. — [[4027cb8d7c04]], [[8d665c260787]], [[eeabb1c60ea9]]

### N13: A hand-formatted file reformatted, the canonical form and no hash moved

- [[1c7464a9041b]]
- [[0211f44eb870]]
- [[1f91e07782b9]]
- **When** `spex edge add` is run with source Comp2, field `implements`, target R1 — an entry the field does not yet hold. — [[1c7464a9041b]], [[0211f44eb870]], [[1f91e07782b9]]
- **Then** exit 0, and the file is read back for its indent, its node fields' key order against the profile and its arrays' order against the declaration. `spex diff --json` against the snapshot reports the `meta` change of `alpha` and its obligations and nothing else, and the same add over a copy left hand-formatted produces a byte-identical file. — [[0211f44eb870]], [[1c7464a9041b]]

### N14: No initialised project and nothing written under `.spex/`

- [[aa2630d67a07]]
- [[3b89fa606202]]
- **When** N1's `spex node add` is run over both. — [[aa2630d67a07]], [[3b89fa606202]]
- **Then** both exit 0 with byte-identical trees under `spec/`, and the initialised copy's `.spex/` is byte-identical before and after. — [[aa2630d67a07]], [[3b89fa606202]]

### N15: A cardinality-one field retargeted by an add, the replaced target and a required field's removal

- [[6e806d72f022]]
- [[4bfcf38eb2b2]]
- **When** `spex edge add` is run with source R1, field `preq_id`, target P2, and then `spex edge remove` with source R1, field `preq_id`, target P2. — [[6e806d72f022]], [[4bfcf38eb2b2]], [[5822def058d9]], [[cee7b1342479]]
- **Then** the add exits 0 and R1's `preq_id` holds P2; the write report carries P1 under `replaced_target`, and its `obligations` carry the completeness entry for R1 — `requirement R1 (…) changed but component Comp1 content leaf unchanged`, since a module requirement's leaf hashes its `preq_id` — and the validator's `requirement_coverage` finding for P1, now derived by nothing, as an obligation. `spex diff --json` reports R1 as `modified` alongside the `meta` change of `alpha`. The remove is refused with the tree unchanged: the error document carries the validator's `schema` entry for the missing required `preq_id`, its `fix` naming the field and its kind, and the id entry for the requirement missing its `preq_id`; [[424df36c73ba]] holds — the same entry with `preq_id` deleted by hand fails `spex validate` with the same two `check` values and messages. Together the two runs check a required cardinality-one field's retarget. — [[4bfcf38eb2b2]], [[6b7687c3b3d8]], [[30c5f075e0d7]], [[f73b0f244590]], [[5822def058d9]], [[424df36c73ba]], [[8d665c260787]], [[cee7b1342479]]

### N19: A required field's unset and the fix naming the field and its kind

- [[d7f19c21f7df]]
- **When** `spex node set` is run with R1's id and `--unset type`. — [[d7f19c21f7df]], [[f93c9f0d7ea1]]
- **Then** non-zero exit and no file changed. The error document carries the validator's `schema` entry for the required `type` missing from R1, its `fix` naming the field and its kind — an enumerated text, `functional` or `non_functional`. [[424df36c73ba]]: the same entry with `type` deleted by hand fails `spex validate` with the same `check` value and message. Unsetting the `preq_id` of R1 is refused too, by the reference-field refusal, as in N20. — [[4027cb8d7c04]], [[f73b0f244590]], [[424df36c73ba]], [[8d665c260787]], [[f93c9f0d7ea1]]

### N20: Ownership refusals, an undeclared field and a name given to both flags

- [[3a55f92be6e0]]
- [[a7b5c30e371b]]
- **When** `spex node set` is run over Comp1 four times — `--field name=Core`, `--field id=000000000000`, `--field content=arch_other.md`, `--field implements=<R1's id>` — then over R1 with `--field preq_id=<P2's id>`, then over Comp1 with `--field colour=red`, then with `alpha`'s module id and `--field path=beta`. — [[3a55f92be6e0]], [[a7b5c30e371b]], [[2f0fdee8df51]], [[4c5269de6a55]], [[891720364479]], [[9018dfdd25d0]]
- **Then** every run exits with the contract-refusal value, the same code a reporter refusal takes, with no file changed, and each `fix` names the surface that owns the field: `spex node rename` for `name`; for `id` and `content`, that the field is derived and nothing sets it; `spex edge add` and `spex edge remove` for `implements` and for `preq_id`; the fields the profile declares on `component` for `colour`, as the validator's `schema` entry for an undeclared property carries them; and for the module id, the hand edit — the `project.json` entry and the `module.json` — exactly as `spex node remove` and `spex node rename` refuse a module id. The refusal for `colour` is the one N4's oracle would find in a hand copy; the other refusals are ownership refusals, each asserted on its exit code and its `fix`. A run over Comp1 with `--field description=x --unset description` is refused likewise, the `fix` saying the name was given to both. — [[4027cb8d7c04]], [[3a55f92be6e0]], [[2f0fdee8df51]], [[4c5269de6a55]], [[891720364479]], [[f93c9f0d7ea1]], [[84233649342d]], [[8d665c260787]], [[54a58fe2e98b]], [[b255546912a7]], [[9018dfdd25d0]], [[a7b5c30e371b]]

### N21: A value already held and a canonical write

- [[c370fb5ea816]]
- **When** `spex node set` is run with R1's id and `--field description=D`, the value the entry already holds. — [[c370fb5ea816]]
- **Then** exit 0, the report says the field already holds the value, `obligations` is empty, the tree is byte-identical and `spex diff --json` against the snapshot reports no change. Given instead the fixture with `alpha/module.json` rewritten by hand as one line with four-space indentation, as in N13, and a snapshot taken after that rewrite: `--field description=D2` exits 0, the file is read back as in N13, and `spex diff --json` reports R1 as `modified` beside the `meta` change of `alpha`, with the one Comp1 obligation of N16 in its `errors` and nothing else; the same set over a copy left hand-formatted produces a byte-identical file. — [[c370fb5ea816]]
