# Leaf and profile tests

## Setup

- [[5626ae2c794a]]
- [[8a6bb9655856]]
- [[3083380bdd61]]
- [[0c8bb6c64061]]
- [[8112e04ee98e]]
- [[f789a037c8fb]]
- [[0c7e57e79157]]
- [[e1d174e01f90]]
- [[d4876c76362c]]
- [[dd494eaff97d]]
- [[af409a7fb1da]]
- [[dd3e20574f7c]]
- [[57a8acb457bd]]

## Scenarios

### L1: The profile's headings and one placeholder per owed link

- [[3a4b2e7e77c4]]
- **When** `spex leaf scaffold` is run with Comp2's id. — [[3a4b2e7e77c4]], [[8a6bb9655856]]
- **Then** exit 0. `arch_comp2.md` exists, opens with `# Comp2`, carries in order the `##` headings the default profile declares under `leaf_sections` for `component`, and carries one placeholder line holding a typed link to Comp1 for the one `uses` edge Comp2 declares. `spex validate` is green, and `scripts/link-check.sh tmp/spec diff.json` passes over the diff the write produced. — [[8a6bb9655856]], [[3a4b2e7e77c4]]

### L2: A non-empty leaf

- [[8cc5b88a89e5]]
- **When** `spex leaf scaffold` is run with Comp2's id. — [[8cc5b88a89e5]], [[4027cb8d7c04]], [[3fa92d26022a]], [[58debe14d4f2]], [[69d29e7c03ce]], [[56ee888cef95]], [[5c7093fbc289]]
- **Then** non-zero exit, the file is byte-identical, and the `fix` names the file and says to empty or move it. The same run over a leaf that is present but zero bytes long exits 0 and writes the skeleton. — [[4027cb8d7c04]], [[8cc5b88a89e5]], [[3fa92d26022a]], [[58debe14d4f2]], [[69d29e7c03ce]], [[56ee888cef95]], [[5c7093fbc289]]

### L3: A leaf already scaffolded

- [[6fece054120c]]
- **When** `spex leaf scaffold` is run again with Comp2's id. — [[6fece054120c]]
- **Then** exit 0, stdout says the leaf already carries the skeleton, and the file is byte-identical. — [[6fece054120c]]

### L4: Headings from the profile

- **When** `spex leaf scaffold` is run with the endpoint's id, and `spex profile show` is run over the same fixture. — [[fe10bb53513b]], [[d996db58603e]], [[8a6bb9655856]], [[3083380bdd61]]
- **Then** the leaf is written at `ep_<slug>.md` with the headings `## Contract` and `## Errors` and nothing else, and those two strings appear, in that order, under the `endpoint` type's `leaf_sections` in what `spex profile show` printed. A `resource` node scaffolded the same way gets its title and its placeholder lines and no `##` heading at all. — [[8a6bb9655856]], [[fe10bb53513b]], [[d996db58603e]]

### L5: The resolved profile and its round trip

- [[026efdba53c9]]
- [[cb7a94b66f52]]
- **When** `spex profile show` is run. — [[026efdba53c9]], [[cb7a94b66f52]]
- **Then** exit 0 and stdout is one JSON document equal, as a JSON value, to the built-in default profile, with `profile_version` 3, `content_prefix` and `leaf_sections` present on every content-bearing type, the `claim` type declared, `ordered` on component, data flow and test section, and the api type's `slots`. Writing that document to `tmp/spec/profile.json` and running `spex profile show` again prints an equal document; `spex validate` over the fixture with that file in place is green. — [[fe10bb53513b]], [[cb7a94b66f52]]

### L6: A version 1 profile and an out-of-range one

- [[b0a040cde1da]]
- [[8c0e52ae58b8]]
- **When** `spex profile show` is run over each. — [[b0a040cde1da]], [[8c0e52ae58b8]]
- **Then** the first exits 0 and prints a document in which every content-bearing type carries the default conventions — `arch_`, `flow_`, `test_` and the default headings — filled in; the second exits non-zero with the one message naming the file, version 4 and the supported range 1 to 3, and `spex validate` over the same fixture fails with the same message. — [[fe10bb53513b]], [[b0a040cde1da]], [[8c0e52ae58b8]]

## Edge Cases

### L7: A node that is not content-bearing

- [[c59c5c11f284]]
- **When** `spex leaf scaffold` is run with the api `demo run`'s id. — [[c59c5c11f284]]
- **Then** non-zero exit, no file written, and the error names the type as carrying no content leaf, the `fix` listing the content-bearing types the profile declares. — [[4027cb8d7c04]], [[c59c5c11f284]]

### L8: Adding a node scaffolds its leaf

- **When** `spex node add` is run with type `data_flow`, module `alpha`, name `Demo flow`, and then `spex leaf scaffold` with the new node's id. — [[5626ae2c794a]], [[6fece054120c]]
- **Then** `flow_demo.md` exists after the add with the `data_flow` headings the profile declares, and the scaffold run reports the skeleton already present and changes nothing. — [[8a6bb9655856]], [[6fece054120c]]

### L9: An ordered leaf in a module with a units file and one without

- [[27e4ee8dfc3d]]
- [[0f6e1b6dd896]]
- **When** `spex leaf scaffold` is run with Comp2's id, then `spex node add` with type `data_flow`, module `alpha`, name `Unit flow`, then `spex validate`. — [[27e4ee8dfc3d]], [[0f6e1b6dd896]]
- **Then** `arch_comp2.md` holds `# Comp2` and the component headings and no placeholder line; `flow_unit.md` holds `## Data Shapes` and `## Steps` and nothing under them; `spex validate` reports no `format` entry for either leaf. Run over `tmp/spec/` intact, which has no units file, the same scaffold of Comp2 writes the placeholder line L1 asserts. — [[27e4ee8dfc3d]], [[0f6e1b6dd896]], [[3a4b2e7e77c4]]
