# Map command tests

## Setup

- [[12a075ed28ce]]
- [[574d085ca59c]]
- [[ef22d0a48c12]]
- [[3108d1e5a7f8]]
- [[f77eb1b19bd3]]
- [[2a7d3f0777d3]]

## Scenarios

### [[38ddf587012f]] with an identity hash key

- **Given** Setup's fixture spec and populated [[c2674677ac57]], and `spex map get <12-hex identity hash of a live node>`. — [[38ddf587012f]]
- **Expected**: stdout parses as JSON holding the node's identity hash, current task id, name, node_type, module, and the sourcing event's git_head and proposal; exit code 0. — [[11418d2285e4]], [[cc01726a4c8b]], [[43d0dd8646fa]]

### [[38ddf587012f]] with a task id key

- **Given** Setup's fixture spec and populated [[c2674677ac57]], and `spex map get <task id>` for the same node. — [[38ddf587012f]]
- **Expected**: stdout is identical to the identity-hash form's, with no flag passed. — [[0be2749c5f2d]], [[9b812f6d2ae8]], [[43c57e040742]]

### [[38ddf587012f]] with an unknown key

- **Given** Setup's fixture spec and populated [[c2674677ac57]], and `spex map get deadbeefdead` — no such node in the [[c2674677ac57]] or the spec. — [[38ddf587012f]]
- **Expected**: stderr names the key; exit code 1. The test asserts an error is returned, not its exact message. — [[5565ffe01b23]], [[fba6838c13fb]], [[30fe380c91ee]]

### [[394ec2c8d669]]

- **Given** Setup's fixture spec and populated [[c2674677ac57]], and `spex map list`. — [[394ec2c8d669]]
- **Expected**: stdout parses as a JSON array with one entry per node that has a task-bearing event, in file order; exit code 0. — [[d4388f4135db]], [[867e59b3793e]], [[cc01726a4c8b]], [[43d0dd8646fa]]

### [[3c8a43221ed2]] on a live node

- **Given** Setup's fixture spec and populated [[c2674677ac57]], and `spex map context <identity hash of a live component>`. — [[3c8a43221ed2]]
- **Expected**: stdout parses as JSON whose arch_file, test_files, flow_files and module_file equal the paths the fixture's declarations give, and whose eid, event, before_head and after_head equal those of the node's latest task-bearing event; every key of the pre-bracket shape is present with its old value; exit code 0. — [[052d3745c727]], [[9617751acd7b]], [[4424a3bb9891]], [[2ec9f3ae19fa]], [[52154e63b9ce]], [[86a18e91ae2b]], [[06134dfff3a2]], [[43d0dd8646fa]]

### [[3c8a43221ed2]] on a live node with no task-bearing event

- **Given** Setup's fixture spec and populated [[c2674677ac57]], and `spex map context <identity hash of a live component the journal has no task-bearing event for>`. — [[3c8a43221ed2]]
- **Expected**: the file set equals the one the declarations give; eid, event, before_head and after_head are null; exit code 0. — [[83de13ceae06]], [[5f404d9a261a]], [[43d0dd8646fa]], [[9617751acd7b]]

### [[3c8a43221ed2]] on a removed node

- **Given** Setup's fixture spec and populated [[c2674677ac57]], and `spex map context <identity hash of the removed node>`. — [[3c8a43221ed2]]
- **Expected**: stdout parses as JSON with the node's name, node_type, module and removing proposal, and eid, event, before_head and after_head equal to its removed event's; `git diff` across the bracket and `git show` on the final leaf both run from these fields; exit code 0. — [[5798f2408053]], [[58f1c9982312]], [[9d4662ebe393]], [[141d6a8085a8]], [[43d0dd8646fa]], [[52154e63b9ce]], [[bf6419792c3b]]

### [[3c8a43221ed2]] with `--render` against its golden file

- **When** `spex map context <identity hash of that component> --render` is run, and then the same command without `--render`. — [[3c8a43221ed2]], [[0c107a1ae7b0]], [[ea626440fe0a]]
- **Then** (the bundle is the whole stdout, bundle contents, golden files, JSON unchanged without the flag): the first exits 0 and its stdout equals the golden bundle byte for byte, with no link syntax left in it; the second's stdout equals byte for byte the JSON it printed before units existed. — [[0c107a1ae7b0]], [[6976de9e6b0f]], [[0b3e7b6b0d28]], [[ea626440fe0a]]

### [[3c8a43221ed2]] with `--render` on a removed node

- **When** `spex map context <identity hash of the removed node> --render` is run, and then `spex map context <a key known to neither spec nor journal> --render`. — [[3c8a43221ed2]], [[d6768dd740cf]], [[5565ffe01b23]]
- **Then** (refused naming the id, exit 1 on an unknown key, biography): both exit 1 with nothing on stdout; the first's stderr names the removed node's id and says it has no leaf to render; the same key without `--render` still prints its biography and bracket with exit code 0. — [[d6768dd740cf]], [[30fe380c91ee]], [[5798f2408053]]

### [[3c8a43221ed2]] with `--render` on a requirement and on a unit

- **When** `spex map context <identity hash of a requirement owning a statement and a rationale> --render` is run, then the same with the identity hash of one of that requirement's units. — [[3c8a43221ed2]], [[c10a0b788926]], [[c422d3c501f1]]
- **Then** (a requirement renders its statements and rationale, a unit's key is refused): the first exits 0 and prints the requirement's line followed by the statement's and the rationale's text, with no link syntax; the second exits 1 with nothing on stdout and stderr naming the requirement as the key to pass. — [[c10a0b788926]], [[c422d3c501f1]]

### Output of [[38ddf587012f]] through `jq`

- **Given** Setup's fixture spec and populated [[c2674677ac57]], and `spex map get <hash>` piped through `jq .`. — [[38ddf587012f]]
- **Expected**: `jq .` parses stdout, and it conforms to the output schema derived from [[65013bcc73e6]]. — [[cc01726a4c8b]]

## Edge Cases

### Absent [[c2674677ac57]] file

- **Given** a directory whose resolved [[c2674677ac57]] file is absent, and `spex map list` run in it. — [[394ec2c8d669]]
- **Expected**: with `.spex/` present but no [[c2674677ac57]] file, the error names [[c318df455dcc]]; with no `.spex/` at all, it names [[063aeb01cdfe]] and the exit code is the not-a-spex-project code; in neither case is a file created. The empty-array answer is checked only by calling mapping store as a library on an absent file. — [[fc8810626ef5]], [[039ddd78605f]], [[52128f0dccec]]

### Integer keys

- **Given** Setup's fixture spec and populated [[c2674677ac57]], and `spex map get 1`. — [[38ddf587012f]]
- **Expected**: the key is looked up as a task id and not found (unless a task literally named `1` exists), with no fallback parse; exit code 1. — [[9b812f6d2ae8]], [[f0c47c7abc68]], [[30fe380c91ee]]

### Malformed line

- **Given** Setup's fixture spec and a [[c2674677ac57]] whose third line is invalid JSON, and `spex map list` over it. — [[394ec2c8d669]]
- **Expected**: stderr carries `map:` and names the offending line and [[c318df455dcc]]; the exit code is the not-a-spex-project code; stdout is empty. — [[cf583a70b71e]], [[7f7f2d225339]], [[491e3d7b8f61]], [[9e6f20bc1e14]]

### Concurrent CLI invocations

- **Given** Setup's fixture spec and populated [[c2674677ac57]], and two parallel `spex map get` calls for different keys. — [[38ddf587012f]]
- **Expected**: both return correct results, and neither takes a lock. — [[039ddd78605f]]
