# Command Dispatch

## Data Shapes

- [[9e620bdb96b3]]

## Steps

### Flow

- One pass. Taking `spex hash-id --module plan --type component --name NodeMatcher` as the worked example: — [[4c23d09b36de]]
- The binary receives the program name, `hash-id` and the six flag words. — [[4de86ad93932]]
- root command selects hash id command by `hash-id`. — [[f9f903944598]]
- hash id command takes `--module`, `--type` and `--name` as its local flags and runs. — [[2c59dfa0a2b4]], [[cfa95d2bf292]], [[8a987a379924]]
- The hash goes to stdout, and the outcome to the exit code. — [[a4db61849484]], [[705532933fdf]], [[818eaf094911]]

### Key Behaviors

- **No args**: `spex`; children under their parent's help. — [[760091e0d1d7]], [[5ab7f31f3c00]]
- **Unknown subcommand**: `spex versio` (unknown command, names the word, on stderr, suggests `version`); `spex foobar`. — [[9b51d8762873]], [[f8a508558747]], [[72be3ad404c8]], [[9998c8e86a86]], [[12f48c934e02]], [[06a664035d84]]
- **Global flags**: `--spec-dir`. — [[3c2e86291f38]], [[ce2e4bb963fd]], [[8a987a379924]], [[f9412a290f21]]
- **Subcommand help**: `spex validate --help`. — [[5c2810e9813f]]
- **Error handling**: message on stderr, non-zero exit. — [[72be3ad404c8]], [[46cbd1beeeef]]

### Completions

- [[c2ef09440ec1]]

### argv → [[b6758cdfabc4]]

- [[f272161fef00]]
- [[86beb5d24086]]
- [[5c5fe5f05e40]]
- [[aa26d6371560]]

### [[b6758cdfabc4]] → subcommand

- [[82128343c50f]]
- [[c2ac7fd1a972]]
- [[58386882d11b]]

### Subcommand → stderr / stdout (exit contract)

- stdout: payload, nothing else. — [[705532933fdf]]
- stderr: error messages. — [[72be3ad404c8]]
- 0 on success, on failure 1 by default. — [[818eaf094911]], [[b6741f556b54]], [[39b70e869cbb]], [[46cbd1beeeef]], [[49870db12722]]
- [[e02757e8cf23]]
- [[6564cbd5f019]]
- [[e8fd07f6d7b5]]
- [[bc51149b20c4]]
- [[3f1738edc77c]]
