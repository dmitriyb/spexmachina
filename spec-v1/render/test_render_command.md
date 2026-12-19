# Render command tests

## Setup

- [[a47d680ff6d6]]
- [[861f13016bd8]]
- [[a08bc06e0e35]]
- [[af15c17daaa8]]
- [[8c6f89214e4b]]
- [[8a7ea367d30a]]
- [[b50c39a96276]]
- [[dce1e8b44c3c]]
- [[74c344aff7c1]]
- [[8abba17d4763]]
- [[8da77ff04a34]]
- [[274b4ac34025]]
- [[e6071526a0d6]]
- [[a8a0b6bd06d9]]
- [[26906cc7f120]]
- [[97782059f0c2]]
- [[7293091751c3]]
- [[7d54b08975e8]]
- [[674fa9d0393b]]
- [[3dcd24981b2b]]
- [[94e9447ed92c]]
- [[38332533d4ca]]
- [[2112353f0722]]
- [[69818e327f4f]]
- [[78057c7c4f47]]
- [[6de6871bf70d]]
- [[0a707f4322e6]]
- [[e5eddb449acd]]
- [[7c717360415a]]
- [[0ef8e18b4a2c]]
- [[c80aef94e0d5]]
- [[a91dfbfda4ef]]
- [[9ba2100553de]]

## Scenarios

### S1: default format

- [[b1d23acf652e]]
- **When** `spex render --spec-dir <dir>` is executed with no `--format` flag. — [[2c08890a5e56]], [[b1d23acf652e]]
- exit code is 0 — [[1adbe2123102]]
- stdout starts with `# ` — [[cd84ca4edafe]], [[558e35253d16]]
- stdout equals that of `spex render --spec-dir <dir> --format markdown` — [[b1d23acf652e]]

### S2: markdown document

- [[41c5eed6ad31]]
- **When** `spex render --spec-dir <dir> --format markdown` is executed. — [[2c08890a5e56]], [[b4b4eba6b551]]
- exit code is 0 — [[1adbe2123102]]
- stdout holds one markdown document — [[41c5eed6ad31]], [[558e35253d16]]
- the document holds the project heading, the project requirements and one section per module — [[3f5cc1520375]], [[cd84ca4edafe]]
- the document holds the text of the `arch_*.md` and `flow_*.md` files and nothing of the test sections — [[7c15c79457ed]], [[fabb7c9ef12a]]
- stderr is empty — [[ca7325ca8975]]

### S3: DOT document

- [[3b3e5a3ac62c]]
- **When** `spex render --spec-dir <dir> --format dot` is executed. — [[2c08890a5e56]], [[45331bdc0bd0]]
- exit code is 0 — [[1adbe2123102]]
- stdout starts with `digraph spec {` — [[3b3e5a3ac62c]]
- stdout holds `subgraph cluster_alpha` and `subgraph cluster_beta` — [[827c48bf5e92]], [[9677cb7eaadd]]
- stdout ends with `}` — [[3b3e5a3ac62c]]
- stderr is empty — [[ca7325ca8975]]

### S3b: DOT edge labels and node shapes

- [[3549891f278f]]
- **When** `spex render --spec-dir <dir> --format dot` is executed. — [[2c08890a5e56]], [[45331bdc0bd0]]
- **Then** exit code is 0 (success); stdout declares each module as `shape=folder` (module shape), each module requirement as `shape=box` (requirement shape), each component as `shape=component` (component shape) and the data_flow as `shape=ellipse` (data flow shape); every node's label is its declared name (name labels); one edge stands for each declared relationship, each with `label="<edge kind>"` (edge labels), `implements` (implements style) and `requires_module` (requires_module style) solid, `uses` dotted (uses style), `preq_id` dashed (preq_id style); `rankdir=LR` appears once at the top of the graph (layout). — [[1adbe2123102]], [[a2b1388e9e5a]], [[25773e13fbad]], [[9ccc2b01d829]], [[1d151a32a110]], [[6d6e66adec69]], [[3549891f278f]], [[9c348e42419a]], [[af9f924e0868]], [[d3de775a16cb]], [[92c8d1827d0d]], [[01f4d29d86a5]]

### S4: JSON document

- [[73f6d1bb69b3]]
- **When** `spex render --spec-dir <dir> --format json` is executed. — [[2c08890a5e56]], [[172d16ca0eac]]
- exit code is 0 — [[1adbe2123102]]
- stdout parses as JSON — [[73f6d1bb69b3]]
- the parsed document has top-level `"nodes"` and `"edges"` arrays — [[80b24fbec5f3]]
- `nodes` holds project, module, requirement, component, data_flow and test_section entries — [[6e655328e624]]
- stderr is empty — [[ca7325ca8975]]

### S5: stdout

- **When** `spex render --spec-dir <dir> --format json` is executed. — [[2c08890a5e56]], [[172d16ca0eac]]
- the rendered content is all on stdout — [[558e35253d16]]
- no file in the spec directory or the working directory is created or modified — [[0aa4010c86c3]]

### S6: piping

- [[e4a26f49a97b]]
- **When** `spex render --spec-dir <dir> --format json | jq '.nodes | length'` is executed in a shell. — [[2c08890a5e56]], [[172d16ca0eac]], [[e4a26f49a97b]]
- the pipeline exits 0 — [[1adbe2123102]]
- its output is one integer, the node count — [[e4a26f49a97b]]
- **When** `spex render --spec-dir <dir> --format dot | dot -Tsvg` is executed (if graphviz is available). — [[2c08890a5e56]], [[45331bdc0bd0]], [[b4e71e3e7097]]
- the pipeline exits 0 — [[1adbe2123102]]
- its output is valid SVG — [[b4e71e3e7097]]

### S7: positional argument

- **When** `spex render /tmp/test-spec` is executed. — [[2c08890a5e56]], [[b50c39a96276]]
- exit code is 1 — [[c0c4c92a0e37]]
- the command returns an error and renders nothing — [[b50c39a96276]]

### S8: spec directory given by the flag

- [[13a4d3366adf]]
- **When** `spex render --spec-dir .` is executed. — [[2c08890a5e56]], [[13a4d3366adf]]
- the working directory is read as the spec root — [[13a4d3366adf]]
- exit code is 0 — [[1adbe2123102]]
- stdout holds the rendered spec — [[558e35253d16]]

### S9: repeated markdown

- [[f9dd60dbf16c]]
- **When** `spex render --spec-dir <dir> --format markdown` is executed twice. — [[2c08890a5e56]], [[b4b4eba6b551]], [[f9dd60dbf16c]]
- the two stdouts are byte-identical — [[f9dd60dbf16c]], [[d8132934f818]]

### S10: repeated JSON

- **When** `spex render --spec-dir <dir> --format json` is executed twice. — [[2c08890a5e56]], [[172d16ca0eac]], [[f9dd60dbf16c]]
- the two stdouts are byte-identical — [[f9dd60dbf16c]]
- the nodes come in declaration order — [[b81df5799e49]], [[d8132934f818]]
- the edges come in the same order in both — [[d8132934f818]]

### S11: slim JSON

- [[7307ef8ca5a3]]
- **When** `spex render --spec-dir <dir> --format json --slim` is executed. — [[2c08890a5e56]], [[7307ef8ca5a3]]
- the command returns no error and stdout parses as JSON — [[1adbe2123102]], [[73f6d1bb69b3]]
- the document has no `edges` key and a non-empty `nodes` array — [[9a4e4977d9bb]]
- no node has a `content` or a `description` key — [[fd864900178d]]
- stdout is strictly smaller than that of `--format json` alone and holds none of the content leaves' text — [[fd864900178d]]

### S12: golden file

- [[94e9447ed92c]]
- **When** `spex render --spec-dir <fixture> --format markdown` is executed over it. — [[2c08890a5e56]], [[94e9447ed92c]]
- **Then** exit code is 0 (success) and stdout equals the golden file byte for byte (golden file); no link syntax is left in it: each leaf item is its unit's text in leaf order (leaf items), each step appears as authored, each link inside a sentence reads as a label or a name (links), each requirement is followed by what it owns (requirement units), each api's units sit under its slots (api slots), a rationale's trailing list is a nested list (trailing lists), and no unit id appears (units as text). — [[1adbe2123102]], [[94e9447ed92c]], [[ab5b68ff5469]], [[908ea9fca1bc]], [[508e8e73a109]], [[32715442bcf5]], [[9758bcf86562]], [[028bdfde75ce]]

### S13: unmigrated spec

- [[42bbd057ee06]]
- **When** `spex render --spec-dir <dir> --format markdown` is executed. — [[2c08890a5e56]], [[42bbd057ee06]]
- **Then** stdout is byte-identical to what the binary that predates units writes for the same fixture (unmigrated spec). — [[42bbd057ee06]]

### S14: units in JSON and not in DOT

- [[4048b3a86574]]
- [[fb8b9a92b07b]]
- **When** `spex render --format json`, `spex render --format json --slim` and `spex render --format dot` are executed over it. — [[2c08890a5e56]], [[4048b3a86574]], [[fb8b9a92b07b]]
- **Then** each exits 0 (success); the JSON graph holds a node of type `claim` for every unit, with its kind, its text and one edge to its owner (units in JSON); the slim table holds every unit's id, type, name and module (slim node fields); the DOT output holds no unit (no unit in DOT) and no edge to one (no edge to a unit). — [[1adbe2123102]], [[4048b3a86574]], [[fd864900178d]], [[fb8b9a92b07b]], [[b15f76ec1156]]

## Edge Cases

### E1: unknown format

- [[7587b09a4fa1]]
- **When** `spex render --spec-dir <dir> --format xml` is executed. — [[2c08890a5e56]], [[7587b09a4fa1]]
- exit code is 1 (rejected format, failure) — [[04e9bed13276]], [[7587b09a4fa1]], [[c0c4c92a0e37]]
- stderr holds a message naming `xml` as not a valid format — [[7587b09a4fa1]], [[ca7325ca8975]]
- stdout is empty — [[abc81ad1060d]]
- the message lists markdown, dot and json — [[a1cb44e7a1ff]]

### E2: missing spec directory

- [[86925ca4ccef]]
- **When** `spex render --spec-dir /tmp/nonexistent-spec-dir` is executed. — [[2c08890a5e56]], [[86925ca4ccef]]
- exit code is 1 — [[c0c4c92a0e37]]
- stderr holds a message that the directory does not exist — [[86925ca4ccef]], [[ca7325ca8975]]
- stdout is empty — [[abc81ad1060d]]

### E3: spec directory without `project.json`

- **When** `spex render --spec-dir <dir>` is executed. — [[2c08890a5e56]], [[86925ca4ccef]]
- exit code is 1 — [[c0c4c92a0e37]]
- stderr holds a message about the missing `project.json` — [[86925ca4ccef]], [[ca7325ca8975]]
- stdout is empty — [[abc81ad1060d]]

### E4: missing content file

- [[e5b82604783b]]
- **When** `spex render --spec-dir <dir>` is executed. — [[2c08890a5e56]], [[e5b82604783b]]
- exit code is 1 — [[c0c4c92a0e37]]
- stderr names `arch_missing.md` and the component that references it — [[e5b82604783b]], [[ca7325ca8975]]
- stdout is empty — [[abc81ad1060d]]

### E5: large spec

- [[74142f784808]]
- **When** `spex render --spec-dir <dir> --format json` is executed. — [[2c08890a5e56]], [[172d16ca0eac]], [[74142f784808]]
- [[54666634c073]]
- all modules, components and content are in stdout — [[74142f784808]]
- [[bcdaccc45fb3]]

### E6: stderr and stdout

- **When** `spex render --spec-dir <dir> --format markdown` is executed. — [[2c08890a5e56]], [[ca7325ca8975]], [[558e35253d16]]
- the warning is on stderr — [[ca7325ca8975]]
- stdout holds the rendered output alone, so a pipe reading it receives no diagnostic — [[558e35253d16]], [[ca7325ca8975]], [[e4a26f49a97b]]

### E7: two outcomes

- [[4782aa8a2d45]]
- 0: success, with the rendered output on stdout — [[1adbe2123102]], [[558e35253d16]]
- 1: an error — missing files, invalid format, parse failure — with exit code 1, details on stderr and nothing on stdout — [[86925ca4ccef]], [[e5b82604783b]], [[7587b09a4fa1]], [[04e9bed13276]], [[b7864fcae64a]], [[1d69280b92e9]], [[ca7325ca8975]], [[abc81ad1060d]]
- [[16cd396c032e]]

### E8: empty format

- **When** `spex render --spec-dir <dir> --format ""` is executed. — [[2c08890a5e56]], [[7587b09a4fa1]]
- exit code is 1 — [[c0c4c92a0e37]]
- stderr holds a message that the format is invalid or empty — [[7587b09a4fa1]], [[ca7325ca8975]]
- alternatively, the empty string is taken as the default format; either behaviour passes as long as it is consistent and documented — [[b1d23acf652e]]

### E9: help

- **When** `spex render --help` is executed. — [[2c08890a5e56]], [[a1cb44e7a1ff]], [[004d77c21594]]
- exit code is 0 — [[1adbe2123102]]
- the output describes the command's usage — [[a1cb44e7a1ff]]
- it lists the `--format` values markdown, dot and json — [[a1cb44e7a1ff]]
- it documents no positional argument: the usage line names the command and flags only — [[004d77c21594]]

### E10: `--slim` with another format

- [[7b7ae81257e3]]
- **When** `spex render --spec-dir <dir> --format markdown --slim` is executed, and again with `--format dot --slim`. — [[2c08890a5e56]], [[7b7ae81257e3]]
- both invocations fail rather than ignore the flag — [[9b1b17e6ab23]]
- the message says `--slim requires --format json` — [[7b7ae81257e3]]
- The spec directory both invocations are pointed at is a valid one, so the refusal is attributable to the flag combination alone and cannot be a read failure wearing the wrong message. That the check runs before the directory is read is [[c56eefd05f42]]'s contract, asserted there rather than here; this scenario does not exercise an unreadable spec — [[9526c2a4118b]]
