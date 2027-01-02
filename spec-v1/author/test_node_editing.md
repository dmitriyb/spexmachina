# Node editing tests

## Setup

- [[cfc8c98294a8]]
- [[872366599fe2]]
- [[c569fcb964fb]]
- [[ff75f45e3705]]
- [[80ef7cfb89ce]]
- [[4b4ba1a6d3d7]]
- [[79ededae37ec]]
- [[b18e8336febd]]
- [[4bdb8872feaa]]
- [[bbc931ebce68]]
- [[054aad550ebf]]
- [[39ece31323d7]]
- [[fb87757ee8d2]]
- [[f1994a5a8643]]

## Scenarios

### N1: A component added

- Take a snapshot of the fixture, run [[e4ce2bde9c43]] with type `component`, module `alpha` and name `Widget`, and read the exit status. — [[1cd96f040f46]], [[b18e8336febd]]
- Read the new entry for `Widget` in `components` of `alpha/module.json`: compare its `id` with what [[6c378662424f]] prints for `--type component --module alpha --name Widget`, and its `content` with `arch_widget.md`. — [[1cd96f040f46]], [[6af9fd9cec30]], [[623e359d9a4c]]
- Look for the file `arch_widget.md` on disk and read its opening line for the heading `# Widget`. — [[1ae688b57831]], [[75a462dfd4f7]]
- Run [[528f91e5fb7d]], look for the one error that an undescribed component earns under the default profile's coverage chain, `test_coverage` for `Widget`, since `T1` does not describe it, and look for the same finding in the command's stdout. — [[e29dcf19b5f5]]
- Run [[d487fc9c4fa5]] with `--json`, look for exactly one `added` change of node type `component` and the `meta` change of module `alpha`, and compare the entries for `Comp1` and `Comp2` in its `errors` array with those the command printed under `obligations` beside the coverage finding. — [[2a47376f20be]], [[e0aa98972281]], [[bac47d760bd0]]

### N2: A project requirement added

- Over the fixture, run [[e4ce2bde9c43]] with type `requirement`, no module, name `New rule`, type field `functional` and priority `2`, and read the exit status. — [[8202c0853150]], [[b18e8336febd]]
- Look in `requirements` of `project.json` for the new entry and its `id`, and compare every `module.json` with its bytes before the run. — [[8202c0853150]], [[1cd96f040f46]], [[6af9fd9cec30]]
- Run [[528f91e5fb7d]], read the one error that it reports, which is for the new requirement, and look for the same finding in the command's stdout, printed before the write. — [[e29dcf19b5f5]], [[0bee983505b3]]

### N3: A module added

- Over the fixture, run [[e4ce2bde9c43]] with type `module` and name `beta`, and read the exit status, every field of the new entry of `modules` in `project.json`, and the whole of the file `tmp/spec/beta/module.json`. — [[51526ba4f25a]], [[e25f7b34aaf0]], [[b18e8336febd]]
- Run [[528f91e5fb7d]], which is green, then run [[2c08890a5e56]] with `--format json --slim`, and look for `beta` among the modules it lists. — [[51526ba4f25a]], [[e25f7b34aaf0]], [[ab9e3dc659e2]]

### N4: An undeclared type

- [[4c861c06cd4b]]
- Over the fixture, run [[e4ce2bde9c43]] with type `impl_section`, module `alpha` and name `Anything`, and read the exit status, the tree and the error's message. — [[33ed91043c74]], [[4c861c06cd4b]], [[bbc931ebce68]], [[054aad550ebf]]
- Look in the error's `fix` for the default profile's `requirement`, `component`, `data_flow`, `test_section`, `api` and `claim`, and for `module`. — [[33ed91043c74]]
- Make the same run over a fixture carrying a `spec/profile.json` that declares `impl_section`, and read the exit status. — [[6862a78f8f48]], [[dffca53a96a5]], [[b18e8336febd]]

### N5: A name the tokenizer would not reproduce

- Over the fixture, run [[e4ce2bde9c43]] with type `api`, module `alpha` and name `demo run [--json]`, read the exit status and the tree, and look in the `fix` for `demo run --json`. — [[b25cc4e3dc58]], [[bbc931ebce68]], [[054aad550ebf]]
- By the parity oracle, write the same entry by hand, and compare the message that [[528f91e5fb7d]] gives for it with the command's. — [[fb87757ee8d2]]

### N6: The removal of a referenced node

- Over the fixture, run [[d0f7520b4171]] with the id of `Comp1`, and read the exit status, the tree and the `fix`. — [[65ea4da6fb76]], [[30c8b01ebe31]], [[bbc931ebce68]], [[054aad550ebf]]
- Look in the error's list for the `uses` of `Comp2`, the `describes` of `T1`, the `provided_by` of the api and the links in `arch_comp2.md` and `test_t1.md`. — [[3e4b5aa617ae]]

### N7: A forced removal

- [[2cb9ccb6a859]]
- Over the fixture, run [[d0f7520b4171]] with the id of `Comp1` and `--force`, read the exit status, look for the entry of `Comp1` and for `arch_comp1.md`, and compare the references the command prints with the list of N6. — [[65ea4da6fb76]], [[386553cb27cd]], [[b18e8336febd]]
- Run [[528f91e5fb7d]], look for the `requirement_coverage` error for `R1`, and compare everything it reports with the list the command printed. — [[2cb9ccb6a859]], [[c4a30b3da943]]
- Run [[d487fc9c4fa5]] with `--json`, which reports one `removed` component. — [[386553cb27cd]]
- Repeat the removal over a variant of the fixture whose `arch_comp2.md` also mentions `Comp1` in plain prose before the removal, and look for the `surviving_name` error for that line in what [[d487fc9c4fa5]] reports. — [[09d1ce0f47da]]

### N8: A rename

- Take a snapshot of the fixture, run [[1035b507e2d9]] with the id of `Comp1` and the new name `Core`, and read the exit status. — [[d7ee136bfe1c]], [[b18e8336febd]]
- Compare the id of `Core` in `alpha/module.json` with what [[6c378662424f]] prints for `--type component --module alpha --name Core`. — [[12dba42aa453]], [[8184e0b2c1e0]]
- Read which id the `uses` of `Comp2`, the `describes` of `T1`, the `provided_by` of the api and the links in `arch_comp2.md` and `test_t1.md` name, and compare the display text of those links with the fixture's. — [[135caf189af5]], [[7f8a9383d6ab]]
- Compare `arch_core.md` with the content `arch_comp1.md` had, and look for `arch_comp1.md` on disk. — [[079291fc5999]]
- Run [[528f91e5fb7d]] and [[d487fc9c4fa5]] with `--json`, and read their errors and the `removed` and `added` components. — [[31b34c07eef4]], [[61d119f3ae17]]
- Whether a `surviving_name` error fires is asserted neither here, for the mentions of `Comp1` that the fixture's prose still carries, nor in N7, for the display text of the dangling links in `arch_comp2.md` and `test_t1.md`. — [[fddd3e5e8b4e]]

### N9: An edge the profile does not permit

- Over the fixture, run [[b0aa34fa5593]] with source `Comp2`, field `describes` and target `Comp1`, a field the profile declares on `test_section`, not on `component`; read the exit status and the tree, and look in the `fix` for `implements` and `uses`. — [[cc4583802e84]], [[665241732927]], [[bbc931ebce68]], [[054aad550ebf]]
- Make a second run with field `uses` and target `R1`, read the exit status and the tree, and look in the `fix` for `component` and for any other target type. — [[b04567147268]], [[bbc931ebce68]], [[054aad550ebf]]

### N10: A cycle

- Over the fixture, where `Comp2` already uses `Comp1`, run [[b0aa34fa5593]] with source `Comp1`, field `uses` and target `Comp2`, and read the exit status, the tree and the error entry. — [[fe9569aedbbc]], [[bbc931ebce68]], [[054aad550ebf]]
- By the parity oracle, write the same `uses` entry by hand, and compare the `dag` message that [[528f91e5fb7d]] gives for it with the command's. — [[fb87757ee8d2]]

### N11: An existing edge added, then removed

- Take a snapshot of the fixture and run [[b0aa34fa5593]] with source `Comp2`, field `uses` and target `Comp1`, and then [[b2f2dd8e0dfc]] with the same three values. — [[451f462dddd9]], [[32a1f53e0cb8]]
- After the add, which exits 0, read its message on stdout, and compare the tree byte for byte with the fixture. — [[451f462dddd9]]
- After the remove, read its exit status and the `uses` of `Comp2`, run [[d487fc9c4fa5]] with `--json` against the snapshot, look for the `meta` change of `alpha` and the meta obligations on `Comp1` and `Comp2`, and compare these with what the remove printed before it wrote. — [[32a1f53e0cb8]], [[2a47376f20be]], [[0bee983505b3]], [[e0aa98972281]], [[b18e8336febd]]

### N16: The description of a module requirement set

- Take a snapshot of the fixture, run [[1aaff8ac0ae3]] with the id of `R1` and `--field description=<new text>`, and read the exit status. — [[2dd363160994]], [[b18e8336febd]]
- Read the description and every other field of `R1` in `alpha/module.json`, and compare the other files of the tree: no other file changes. — [[2dd363160994]], [[27cbb224bd00]]
- Read the `obligations` of the write report, whose one entry, that of the requirement-changed rule, is of type `incomplete_change` with `path` the id of `R1` and `related` naming `Comp1` alone, and look for a meta obligation for `Comp2`. — [[0bee983505b3]], [[2a47376f20be]]
- Run [[d487fc9c4fa5]] with `--json` against the snapshot, look for `R1` as `modified` beside the `meta` change of `alpha`, and compare the `errors` array with that single entry. — [[e0aa98972281]]
- By the parity oracle in its accepting direction, write the same description by hand into the `module.json` of a copy, and read the entry that [[d487fc9c4fa5]] with `--json` gives over it. — [[f1994a5a8643]]

### N17: The priority of a project requirement set

- Take a snapshot of the fixture, where `P1` carries `priority` `1`, run [[1aaff8ac0ae3]] with the id of `P1` and `--field priority=2`, and read the exit status. — [[2dd363160994]], [[b18e8336febd]]
- Read `project.json`, which carries `priority` `2` on `P1` as a number, not a string, and compare every `module.json`: none changes. — [[b23288195fa4]], [[2dd363160994]]
- Look in `obligations` for the one `incomplete_change` entry with `path` the id of `P1` and `related` naming `Comp1`, reached through `R1`; then run [[d487fc9c4fa5]] with `--json` against the snapshot, look for `P1` as `modified`, and compare the entry there with that one. — [[37f987016e20]], [[e0aa98972281]]
- Run [[1aaff8ac0ae3]] on `P1` with `--unset priority`, and read the tree and the entry that the error carries. — [[4a489c670612]], [[054aad550ebf]]
- Make a second run on `P1` with `--field priority=five`, read the tree and the error document's entry for `priority`, and look in its `fix` for the field as an integer in the range `0` to `4`. — [[0c180f7f411d]], [[054aad550ebf]]
- Run [[1aaff8ac0ae3]] over `R1` with `--field type=optional`, read the tree, and look in the `fix` for `functional` and `non_functional`. — [[0c180f7f411d]], [[054aad550ebf]]
- By the parity oracle, run [[528f91e5fb7d]] over the hand copy with `"priority": "five"`, and compare its `schema` entry with the command's. — [[fb87757ee8d2]]

### N18: The pending mark of a derived requirement unset

- In the fixture, where `P2` declares `derivation: pending` and [[528f91e5fb7d]] prints the `pending_derivation` note for it, declare a module requirement `R2` in `alpha` with `preq_id` `P2` by [[e4ce2bde9c43]] and make `Comp2` implement `R2` by [[b0aa34fa5593]]. The note is then already gone; take the snapshot after those two commands. — [[6862a78f8f48]], [[32a1f53e0cb8]]
- Now that a module derives `P2`, remove its pending mark: run [[1aaff8ac0ae3]] with the id of `P2` and `--unset derivation`, and read the exit status, every field of the entry of `P2` in `project.json`, and `obligations`. — [[0a9bc7ff9c0d]], [[27cbb224bd00]], [[66c96f2318b1]], [[b18e8336febd]]
- Run [[528f91e5fb7d]], which is green with no note, then run [[d487fc9c4fa5]] with `--json` against the snapshot, which reports exactly one change, the `meta/project` envelope leaf, and `errors: []`. — [[66c96f2318b1]], [[2a47376f20be]]
- Run `--unset derivation` on `P2` a second time, read the exit status and what it prints about the field, and compare the tree byte for byte. — [[9ecf11b254e2]]

### N22: Two units added

- Bring the fixture to `spec_version` 2 with an `alpha/claims.json` holding one statement owned by `Comp1`, and with `arch_comp1.md`, `arch_comp2.md` and `test_t1.md` rewritten as ordered leaves, that of `Comp1` listing its statement, and take a snapshot of it. — [[c8d388ece038]], [[2417f45a6091]]
- Run [[e4ce2bde9c43]] with `--type claim`, owner `Comp1`, kind `statement` and a text, then again with owner `Comp1` and the first new unit's item named as the one to insert after, and read the exit status of each run. — [[5212367753e5]], [[2417f45a6091]], [[b18e8336febd]]
- After each run, look in `alpha/claims.json` for the new unit, read the form of its `name`, and compare its `id` with what `spex hash-id --type claim --module alpha --name <that token>` prints. — [[c8d388ece038]], [[4eaaef155dfe]], [[6af9fd9cec30]]
- After each run, read `arch_comp1.md` for the new unit item and its place, and compare all files line by line with those before the run. — [[2417f45a6091]]
- Run [[528f91e5fb7d]], which is green, and [[d487fc9c4fa5]] with `--json`, which reports the two units added and the leaf of `Comp1` modified, with an empty `errors` array. — [[c8d388ece038]], [[2417f45a6091]]

### N23: A linked unit removed, renamed and set

- Start from the N22 tree after both runs, with the leaf of `T1` listing the first new unit as a reference. — [[2ee334370ebf]]
- Run [[d0f7520b4171]] with the first new unit's id, read the tree and the `fix`, and compare the site that the error names with the item in `test_t1.md`. — [[65ea4da6fb76]], [[3e4b5aa617ae]], [[2ee334370ebf]], [[054aad550ebf]]
- Then run [[1035b507e2d9]] with the same id and any name, and read the tree and the `fix`. — [[d5a0cd96a03b]], [[054aad550ebf]]
- Then run [[1aaff8ac0ae3]] with the same id and a new `text`, and read the exit status and every field of the unit's entry. — [[2dd363160994]], [[27cbb224bd00]], [[b18e8336febd]]
- Remove the item of `T1`, run the removal again, read the exit status, look for the unit's entry and for its line in `arch_comp1.md`, and compare the rest of the tree with that before the run. — [[386553cb27cd]], [[3b4a1e6b373f]], [[b18e8336febd]]

### N24: The owner of a unit

- Start from the N22 tree after both runs, and from a copy of the original fixture at `spec_version` 2 with no units file. — [[98f9068bc3d1]]
- Run [[b0aa34fa5593]] with the first new unit's id, field `owner` and the id of `Comp2`, and read the tree and the `fix`. — [[31da4dde1c36]], [[054aad550ebf]]
- Over the copy, run [[e4ce2bde9c43]] with `--type claim` and owner `Comp1`, and again with the project as owner; after each, read the tree, look for a units file in `alpha` and beside `project.json`, and read the `fix`. — [[98f9068bc3d1]], [[054aad550ebf]]
- Over the N22 tree, run [[d0f7520b4171]] with the id of `Comp1`, and look in the error, beside the other inbound references, for each unit `Comp1` owns and for `alpha/claims.json`. — [[65ea4da6fb76]], [[3e4b5aa617ae]]
- Then run [[1035b507e2d9]] with the id of `Comp1` and the new name `Core`, read the exit status and the `owner` of every unit that named `Comp1`, and run [[528f91e5fb7d]]. — [[135caf189af5]], [[31b34c07eef4]], [[b18e8336febd]]

### N25: The description of a module set

- Take a snapshot of the fixture, whose `alpha` module carries one description in `project.json` and a different one in `alpha/module.json`. — [[34174ab778f3]]
- Run [[1aaff8ac0ae3]] with the module id of `alpha` and a new `description`, read the exit status, and compare the two descriptions with each other byte for byte and the other fields of both files with the fixture's. — [[34174ab778f3]], [[27cbb224bd00]], [[b18e8336febd]]
- Compare the meta obligations the report of that run lists with those that [[d487fc9c4fa5]] with `--json` then reports. — [[2a47376f20be]], [[0bee983505b3]], [[e0aa98972281]]
- Run [[1aaff8ac0ae3]] with the same id and `--field path=beta`, then with the same id and `--unset description`, and read the tree and the `fix` after each. — [[42ed3a9fa4c3]], [[054aad550ebf]]

## Edge Cases

### N12: A cross-module target on a module-local field

- Over the fixture with a second module `beta` declaring component `Other`, run [[b0aa34fa5593]] with the api `demo run` of `alpha` as source, field `provided_by` and target `Other`. — [[31a225afd438]]
- Read the exit status and the tree, look in the error for the validator's `provided_by is module-local` message, and compare the permissible targets that the `fix` names with the components of `alpha`. — [[31a225afd438]], [[fb87757ee8d2]], [[bbc931ebce68]], [[054aad550ebf]]

### N13: An edge added to a hand-formatted file

- Rewrite `alpha/module.json` of the fixture by hand as one line with four-space indentation, and take the snapshot after that rewrite. — [[e31a02e5c89f]]
- Run [[b0aa34fa5593]] with source `Comp2`, field `implements` and target `R1`, an entry the field does not yet hold, and read the exit status and the file's indent, key order and array order. — [[6d9415a5eec6]], [[b18e8336febd]]
- Run [[d487fc9c4fa5]] with `--json` against the snapshot, and look for anything besides the `meta` change of `alpha` and its obligations. — [[e31a02e5c89f]], [[2a47376f20be]]
- Run the same add over a copy left hand-formatted, and compare the two files byte for byte. — [[6d9415a5eec6]]

### N14: No initialised project

- Take the fixture with no `.spex/` directory and a copy of it with an initialised, healthy `.spex/`, run the [[e4ce2bde9c43]] of N1 over both, and read both exit statuses. — [[76873242d95a]], [[b18e8336febd]]
- Compare the two trees under `spec/` with each other, and the `.spex/` of the initialised copy before and after the run, byte for byte. — [[76873242d95a]], [[1e785de2f5b2]]

### N15: A required field of cardinality one retargeted

- Take a snapshot of the fixture, where the `preq_id` of `R1` holds `P1`, run [[b0aa34fa5593]] with source `R1`, field `preq_id` and target `P2`, read the exit status and the `preq_id` of `R1`, and look for `P1` in the write report. — [[2f710d05c1b4]], [[ec19b73ab3e1]], [[b18e8336febd]]
- In the report's `obligations`, look for the completeness entry for `R1`, `requirement R1 (…) changed but component Comp1 content leaf unchanged`, which arises because a module requirement's leaf hashes its `preq_id`, and for the validator's `requirement_coverage` finding for `P1`, now derived by nothing. — [[0bee983505b3]], [[e29dcf19b5f5]]
- Run [[d487fc9c4fa5]] with `--json`, and look for `R1` as `modified` alongside the `meta` change of `alpha`. — [[2f710d05c1b4]], [[373a7b2b77e7]], [[2a47376f20be]]
- Then run [[b2f2dd8e0dfc]] with source `R1`, field `preq_id` and target `P2`, and read the tree, the entries of the error document and the `fix`. — [[f90ee89b7fbb]], [[27e18833c5a5]], [[054aad550ebf]]
- By the parity oracle, delete `preq_id` by hand from the same entry, run [[528f91e5fb7d]] over the copy, and compare the `check` values and messages of its two entries with the command's. — [[fb87757ee8d2]], [[f90ee89b7fbb]]

### N19: A required field unset

- [[27e18833c5a5]]
- Over the fixture, run [[1aaff8ac0ae3]] with the id of `R1` and `--unset type`, read the exit status, the tree and the error document's entry for `type`, and look in its `fix` for `type` and for an enumerated text, `functional` or `non_functional`. — [[4a489c670612]], [[27e18833c5a5]], [[bbc931ebce68]], [[054aad550ebf]]
- By the parity oracle, delete `type` by hand from the same entry, and compare the `check` value and message that [[528f91e5fb7d]] gives for it with the command's. — [[fb87757ee8d2]]
- Run [[1aaff8ac0ae3]] over `R1` with `--unset preq_id`, to which the rule that N20 checks applies before requiredness is ever considered, and read the `fix` and the entries of the error. — [[d0d2619812f1]], [[fc7b4799c575]]

### N20: Fields another surface owns

- Over the fixture, run [[1aaff8ac0ae3]] over `Comp1` four times, with `--field name=Core`, `--field id=000000000000`, `--field content=arch_other.md` and `--field implements=<R1's id>`, and then over `R1` with `--field preq_id=<P2's id>`. — [[fbda4f94b248]], [[196e08dee169]], [[d0d2619812f1]]
- Then run it over `Comp1` with `--field colour=red`, and with the module id of `alpha` and `--field path=beta`. — [[4e52d0c7f8f3]], [[42ed3a9fa4c3]]
- After every run, read the exit status, the tree and the `fix`. — [[fc7b4799c575]], [[bbc931ebce68]], [[054aad550ebf]]
- By the parity oracle of N4, compare the refusal for `colour` with what [[528f91e5fb7d]] reports over a hand copy carrying the field; assert each of the others, the ownership refusals, on its exit code and its `fix`. — [[4e52d0c7f8f3]], [[fb87757ee8d2]], [[fc7b4799c575]]
- Run [[1aaff8ac0ae3]] over `Comp1` with `--field description=x --unset description`, and read the exit status, the tree and the `fix`. — [[0a9bc7ff9c0d]], [[bbc931ebce68]], [[054aad550ebf]]

### N21: The current value set, and a hand-formatted file

- Take a snapshot of the fixture, where the description of `R1` is D, and run [[1aaff8ac0ae3]] with the id of `R1` and `--field description=D`, the value the entry already holds. — [[9ecf11b254e2]]
- Read the exit status, what the report says of the value, its `obligations`, which is empty, and the bytes of the tree, and look for any change in what [[d487fc9c4fa5]] with `--json` reports against the snapshot. — [[9ecf11b254e2]]
- Start instead from the hand-formatted fixture of N13 and the snapshot taken there; run the set with `--field description=D2`, and read the exit status and the file's indent, key order and array order. — [[6d9415a5eec6]], [[b18e8336febd]]
- Run [[d487fc9c4fa5]] with `--json`, and look for anything besides `R1` as `modified` with the one `Comp1` obligation of N16. — [[e31a02e5c89f]], [[0bee983505b3]]
- Run the same set over a copy left hand-formatted, and compare the two files byte for byte. — [[6d9415a5eec6]], [[1e785de2f5b2]]
