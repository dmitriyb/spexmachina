# Leaf and profile tests

## Setup

- [[91390c9f943e]]
- [[52fc810d83ee]]
- [[35a8cc6d8c2a]]
- [[cff73c7aa2bc]]
- [[89b6d84b7088]]

## Scenarios

### L1: Headings and placeholders of a skeleton

- Take `tmp/spec/` with `arch_comp2.md` deleted and `alpha/module.json` unchanged, so that `Comp2` is a declared component whose leaf is missing. — [[ead506728583]]
- Run [[eecc2fb02918]] with the id of `Comp2`, and read the exit status and the directory for `arch_comp2.md`. — [[ead506728583]], [[b18e8336febd]]
- Read the first line of `arch_comp2.md` for `# Comp2`, compare its `##` headings in order with the `leaf_sections` that the default profile declares for `component`, and look in its placeholder lines for the link to `Comp1`, the target of the one `uses` edge that `Comp2` declares. — [[75a462dfd4f7]], [[ac6fdda66803]], [[9410bf7e241d]], [[3b65e2d11d05]]
- Run [[528f91e5fb7d]], which is green, then run `scripts/link-check.sh tmp/spec diff.json` over the diff that the write produced, which passes. — [[3b65e2d11d05]]

### L2: A non-empty leaf

- Over `tmp/spec/` intact, where `arch_comp2.md` holds prose, run [[eecc2fb02918]] with the id of `Comp2`, read the exit status and the `fix`, and compare the bytes of the file before and after. — [[3eeb817a39d9]], [[f2de4c0704da]], [[bbc931ebce68]], [[054aad550ebf]]
- Repeat the same run over a leaf that is present but zero bytes long, and read the exit status and the file. — [[ead506728583]], [[b18e8336febd]]

### L3: A second run

- Over `tmp/spec/` after L1, run [[eecc2fb02918]] again with the id of `Comp2`, read the exit status and stdout, and compare the bytes of the file before and after. — [[57ede150ba8a]]

### L4: Headings from a custom profile

- Over `tmp/custom/` with an `endpoint` node declared in `alpha/module.json` and no leaf on disk, run [[eecc2fb02918]] with the id of the endpoint, and run [[574e8085f3c9]] over the same fixture. — [[ac6fdda66803]], [[b734f4fdb3cc]]
- Read the leaf at `ep_<slug>.md` for the headings `## Contract` and `## Errors` and for anything else, and compare the two strings and their order with the `leaf_sections` of `endpoint` in the printed profile. — [[ead506728583]], [[ac6fdda66803]], [[b734f4fdb3cc]]
- Scaffold a `resource` node the same way, and read its title, its placeholder lines and its `##` headings. — [[ac6fdda66803]], [[75a462dfd4f7]], [[9410bf7e241d]]

### L5: The default profile and its round trip

- Over `tmp/spec/` with no `spec/profile.json`, run [[574e8085f3c9]], read the exit status, and compare stdout, as a JSON value, with the built-in default profile. — [[59f5c9ed0e0d]], [[55f4d4f8ea34]], [[738e732d8c9f]], [[b18e8336febd]]
- Read in the document the `profile_version`, and look for `content_prefix` and `leaf_sections` on every content-bearing type, for the `claim` type, for `ordered` on component, data flow and test section, and for the `slots` of the api type. — [[55f4d4f8ea34]], [[b734f4fdb3cc]]
- Write that document to `tmp/spec/profile.json`, run [[574e8085f3c9]] again, and compare the two documents. — [[05904cb6389d]]
- Run [[528f91e5fb7d]] over the fixture with that file in place, which is green. — [[05904cb6389d]], [[02491b9a0766]]

### L6: A version 1 and a version 4 profile

- Take `tmp/spec/` with a `spec/profile.json` at `profile_version` 1 that declares the default types without `content_prefix` or `leaf_sections`, and a copy that declares `profile_version` 4, and run [[574e8085f3c9]] over each. — [[59f5c9ed0e0d]], [[e41876a9ec68]]
- For `profile_version` 1, read the exit status, which is 0, and look in the printed document for the default conventions on every content-bearing type, the prefixes `arch_`, `flow_` and `test_` and the default headings. — [[59f5c9ed0e0d]], [[b18e8336febd]]
- For `profile_version` 4, read the exit status, look in the message for the file, version 4 and the supported range 1 to 3, and compare the message with the one that [[528f91e5fb7d]] fails with over the same fixture. — [[e41876a9ec68]], [[749f8e9de193]]

## Edge Cases

### L7: A node that is not content-bearing

- Over `tmp/spec/`, run [[eecc2fb02918]] with the id of the api `demo run`, read the exit status, the error and its `fix`, and compare the files on disk before and after. — [[4432f42b3c6b]], [[bbc931ebce68]], [[054aad550ebf]]

### L8: A leaf scaffolded by adding its node

- Over `tmp/spec/`, run [[e4ce2bde9c43]] with type `data_flow`, module `alpha` and name `Demo flow`, and then [[eecc2fb02918]] with the id of the new node. — [[1ae688b57831]], [[57ede150ba8a]]
- After the add, look for `flow_demo.md` on disk, and compare its headings with those that the profile declares for `data_flow`. — [[1ae688b57831]], [[69645996a3f0]], [[6647aca5618d]], [[ac6fdda66803]]
- Read what the scaffold run reports, and compare the leaf before and after that run. — [[57ede150ba8a]]

### L9: Ordered leaves with and without a units file

- Take `tmp/spec/` at `spec_version` 2 with an `alpha/claims.json` that holds one statement owned by `Comp1`, with `arch_comp1.md` and `test_t1.md` rewritten as ordered leaves, the one of `Comp1` listing its statement, and with `arch_comp2.md` deleted. — [[2f3ffc47cc5d]]
- Run [[eecc2fb02918]] with the id of `Comp2`, then [[e4ce2bde9c43]] with type `data_flow`, module `alpha` and name `Unit flow`, then [[528f91e5fb7d]]. — [[2f3ffc47cc5d]], [[1ae688b57831]]
- Read `arch_comp2.md` for `# Comp2`, the component headings and any placeholder line. — [[2f3ffc47cc5d]]
- Read `flow_unit.md` for `## Data Shapes` and `## Steps`, and for anything under them. — [[2f3ffc47cc5d]], [[ac6fdda66803]]
- [[528f91e5fb7d]] reports no `format` entry for either leaf, `arch_comp2.md` or `flow_unit.md`. — [[2f3ffc47cc5d]], [[926daaf6b57e]]
- Run the same scaffold of `Comp2` over `tmp/spec/` intact, which has no units file, and look in the leaf for the placeholder line that L1 asserts. — [[876affddd29c]], [[9410bf7e241d]]
