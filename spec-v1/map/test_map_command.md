# Map command tests

## Setup

- [[543ee2d3a48b]]
- [[cfe2e4787194]]
- [[45a814ea1670]]
- [[801ff95cc373]]
- [[08838d6ae31c]]

## Scenarios

### [[38ddf587012f]] by identity hash

- `spex map get <12-hex identity hash of a live node>` runs on the fixture spec and its populated [[c2674677ac57]]; stdout is parsed as JSON, and its fields and the exit code are read. — [[b5b1bc3c9a98]], [[8dc5bfad09c4]]

### [[38ddf587012f]] by task id

- `spex map get <task id>` runs on the fixture spec and its populated [[c2674677ac57]] for the same live node as the scenario by identity hash; its stdout is compared with that of the identity-hash form. — [[f78935c8bb85]]

### [[38ddf587012f]] with an unknown key

- `spex map get deadbeefdead` runs on the fixture spec and its populated [[c2674677ac57]], neither of which holds such a node; the exit code is read, and the test looks at whether an error is returned, not at its exact message. — [[99dc6177d4cc]], [[8dc5bfad09c4]]

### [[394ec2c8d669]] of the fold

- `spex map list` runs on the fixture spec and its populated [[c2674677ac57]]; stdout is parsed as JSON, its entries and their order are compared with the task-bearing events, and the exit code is read. — [[9cf325dd6edf]], [[a2ebbc501355]], [[8dc5bfad09c4]]

### [[3c8a43221ed2]] on a live node

- `spex map context <identity hash of a live component>` runs on the fixture spec and its populated [[c2674677ac57]]; stdout is parsed as JSON, its paths are compared with the declarations of the spec and its bracket with the [[c2674677ac57]], and the exit code is read. — [[689bef55a615]], [[bae1e1241993]], [[cfff9cd88506]], [[8f29e185f18b]], [[8dc5bfad09c4]]

### [[3c8a43221ed2]] on a live node with no task-bearing event

- `spex map context` runs on the fixture spec and its populated [[c2674677ac57]] with the identity hash of a live component that the [[c2674677ac57]] has no task-bearing event for; the file set, the four bracket fields and the exit code are read. — [[bae1e1241993]], [[80da7239abb2]], [[8dc5bfad09c4]]

### [[3c8a43221ed2]] on a removed node

- `spex map context <identity hash of the removed node>` runs on the fixture spec and its populated [[c2674677ac57]]; stdout is parsed as JSON, the biography, the removing proposal and the bracket are compared with the node's `removed` event, and the exit code is read. — [[826978bb5f8b]], [[da2dee93670b]], [[eaf8a4332749]], [[8dc5bfad09c4]]

### [[3c8a43221ed2]] with `--render` against the golden file

- `spex map context <identity hash of that component> --render` runs for the component that has a golden bundle; its stdout is compared byte for byte with the golden bundle and searched for link syntax, and the exit code is read. — [[615abe6c5188]], [[a59ef849e557]], [[08838d6ae31c]], [[8dc5bfad09c4]]
- The same command then runs without `--render`; its stdout is compared byte for byte with the JSON blob of the component's paths and bracket, which the units do not change. — [[d6acfeb6f2ec]], [[689bef55a615]]

### [[3c8a43221ed2]] with `--render` on a removed node

- `spex map context <identity hash of the removed node> --render` runs on the fixture spec and its populated [[c2674677ac57]], and then `spex map context --render` with a key known to neither the spec nor the [[c2674677ac57]]; the exit code, stdout and stderr of both are read. — [[6565f46b0d7f]], [[cf132f777e56]], [[8dc5bfad09c4]]
- The key of the removed node is given again without `--render`, and the same is read as in the scenario of a removed node. — [[826978bb5f8b]], [[cfff9cd88506]], [[8dc5bfad09c4]]

### [[3c8a43221ed2]] with `--render` on a requirement and on a unit

- `spex map context <identity hash of a requirement owning a statement and a rationale> --render` runs on the baseline fixtures; the exit code is read, and stdout is compared with the requirement's line and the texts of its two units and searched for link syntax. — [[615abe6c5188]], [[8dc5bfad09c4]]
- The same command runs with the identity hash of one of that requirement's units; the exit code, stdout and stderr are read. — [[bd7b5012affb]], [[cf132f777e56]], [[8dc5bfad09c4]]

### Consistency of the output format

- `spex map get <hash>` runs on the fixture spec and its populated [[c2674677ac57]], piped through `jq .`; the result is checked against the output schema. — [[7f4f163f4872]]

## Edge Cases

### No [[c2674677ac57]]

- `spex map list` runs in a directory whose resolved [[c2674677ac57]] file is absent, once with a `.spex/` that lacks only that file and once with no project state at all; the error, for the command that it names in each case, and the exit code are read, and the directory is compared with its state before the run. — [[4b2b4c765a43]], [[8dc5bfad09c4]], [[b335abd0bbc0]]
- [[205e67ca4aad]] is called as a library on an absent [[c2674677ac57]] file, and its answer is read. — [[e1c9e3280140]]

### An integer key

- `spex map get 1` runs on the fixture spec and its populated [[c2674677ac57]], in which no task is literally named `1`, and the exit code is read. — [[f78935c8bb85]], [[99dc6177d4cc]], [[8dc5bfad09c4]]

### A malformed line

- `spex map list` runs over the fixture spec and a [[c2674677ac57]] whose third line is invalid JSON; stderr, which carries `map:`, and the exit code are read. — [[80345e7fc4c7]], [[8dc5bfad09c4]]

### Concurrent invocations

- Two `spex map get` calls for different keys run in parallel on the fixture spec and its populated [[c2674677ac57]], and both return correct results. — [[13f87fcf73bb]]
