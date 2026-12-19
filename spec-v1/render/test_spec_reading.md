# Spec reading tests

## Setup

- [[4f7eebe876c9]]
- [[fdb31e1df23e]]
- [[822ecd77961f]]

## Edge Cases

### S9: declared node types

- **When** `ReadSpec(specDir)` is called. — [[7d1150c19724]], [[4252f5fdbcf1]]
- **Then:** the returned graph holds both endpoint nodes with their ids, names and loaded content, as it holds component nodes (declared node types, JSON node types, markdown node types); under the default profile the read set is compared with today's arrays. — [[4f7eebe876c9]], [[e4419d6caee9]], [[55b426380b2c]], [[4252f5fdbcf1]]

### S10: units attached to owners

- [[976ab355cdf0]]
- **When** `spex render --format markdown` is run over it, and over a copy whose module `claims.json` is not valid JSON. — [[2c08890a5e56]], [[b7864fcae64a]]
- **Then** the first exits 0 (success) with every unit's text beside its owner (units as text): the requirement's statement under its line (requirement units), the term's text under the module's description (module units), the component's statement in place of its leaf item (leaf items); the second exits 1 (failed read) with one message naming the units file and the module (units file error) and nothing on stdout (empty stdout). — [[1adbe2123102]], [[028bdfde75ce]], [[508e8e73a109]], [[a199a06da1b7]], [[ab5b68ff5469]], [[b7864fcae64a]], [[f29cb8b0ff13]], [[abc81ad1060d]]
