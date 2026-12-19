# Merkle command tests

## Setup

- [[10480b07cfa4]]
- [[e7a520bc687f]]
- [[9f4fc1c60aa6]]
- [[87ebf06c00e0]]
- [[4c9c4667d525]]
- [[1e6deb1c1408]]
- [[0938eeee22a3]]
- [[6499730ddd3e]]
- [[847e5d578f41]]
- [[111c435c55a7]]
- [[baf80293c3a1]]
- [[9296702e11f0]]
- [[505647100d64]]
- [[db7835cf6fdd]]
- [[57e76d6d8f9c]]
- [[e6676db77b76]]
- [[a92fb9e213db]]
- [[48c5cd7a1644]]
- [[a781f73418d9]]
- [[9c745431dae2]]
- [[e72a61e41ead]]
- [[f59c5a15d494]]
- [[07048a4cae81]]
- [[4fa0af7ed5b3]]
- [[208a721a41b0]]
- [[9b61f83f76b8]]
- [[4ab2267a277b]]
- [[cc62a7e8cd6c]]
- [[050c9c881927]]

## Scenarios

### S1: Diff against the seed and success without errors

- [[baf80293c3a1]]
- [[cb5cccda6d8f]]
- **When** `runDiff(tmpdir)` is called — [[d487fc9c4fa5]]
- **Then** exit code is 0 — [[cb5cccda6d8f]]
- **And** stdout lists every spec leaf (component, data_flow, test_section, requirement, meta) as `added` — [[cd929e7ced91]]
- **And** every change carries an impact classification consistent with its node type — [[8fc031d10092]], [[8f7aa56f50e0]], [[be52d53be15a]], [[150ebde6f75b]]

### S2: The JSON report and its keys

- [[4df076fa2cd2]]
- [[ff58584b5c48]]
- **When** `runDiff(tmpdir, "--json")` is called — [[d487fc9c4fa5]], [[4df076fa2cd2]]
- **Then** exit code is 0 — [[cb5cccda6d8f]]
- **And** stdout is valid JSON — [[4df076fa2cd2]]
- **And** the JSON is an object with `changes`, `errors` and `summary` keys, the `changes` array carrying one entry per leaf with `path`, `type`, `impact`, `module` and `node_type` fields — [[ff58584b5c48]], [[52058c700062]], [[70cabf369f77]], [[a9745af99fbd]], [[f1c507955a51]]
- **And** the structure is suitable for piping to [[ca0f477fdded]] (its input) or `jq` — [[dfc5cde2b5e6]]
- **And** the same checks hold when the diff is empty, fully added or mixed — [[4df076fa2cd2]], [[70cabf369f77]]

### S3: A test_section change and only changed leaves

- [[058878c0beb8]]
- [[2b9e635b9401]]
- **When** `alpha/test_comp1.md` is modified (content appended) — [[058878c0beb8]]
- **And** `runDiff(tmpdir)` is called — [[d487fc9c4fa5]]
- **Then** exit code is 0 — [[cb5cccda6d8f]]
- **And** stdout reports `alpha/test_comp1.md` (or its identity hash) as `modified` with impact `impl_only` — [[9c691f740ea4]], [[058878c0beb8]]
- **And** no other leaves are listed as changed — [[2b9e635b9401]]
- **And** the interior hashes of `alpha` and the root are not listed as changes (interior nodes) — [[fa5be68e7380]]

### S4: A component change and its level

- [[c986698804e3]]
- [[83a460a8be6a]]
- **When** `alpha/arch_comp1.md` is modified — [[c986698804e3]]
- **And** `runDiff(tmpdir)` is called — [[d487fc9c4fa5]]
- **Then** stdout reports `alpha/arch_comp1.md` as `modified` with impact `arch_impl` — [[c986698804e3]]

### S5: A meta leaf change and the structural level

- [[08a0629535ed]]
- [[9609ddb5d16c]]
- **When** `alpha/module.json` is modified (e.g., a new component added to the JSON) — [[08a0629535ed]]
- **And** `runDiff(tmpdir)` is called — [[d487fc9c4fa5]]
- **Then** stdout reports the change as `modified` with impact `structural` — [[9c691f740ea4]]

### S6: The --snapshot flag and any previous state

- [[fab08e49e1ca]]
- [[7780bf337ac7]]
- **When** `runDiff(tmpdir, "--snapshot", customPath)` is called — [[fab08e49e1ca]]
- **Then** the diff is computed against the custom snapshot, not the resolved default inside `.spex/` — [[fab08e49e1ca]]
- [[0edc1d4f24c9]]
- [[26850016378e]]

### S7: Per-change classification

- [[6b5ac61105f0]]
- **When** both `alpha/test_comp1.md` and `alpha/arch_comp1.md` are modified — [[058878c0beb8]], [[c986698804e3]]
- **And** `runDiff(tmpdir, "--json")` is called — [[d487fc9c4fa5]], [[4df076fa2cd2]]
- **Then** the JSON output lists both changes individually — [[6b5ac61105f0]]
- **And** both changes have `module` set to alpha's module name — [[5d10a41acc02]]
- **And** `summary.by_impact` counts one `impl_only` and one `arch_impl`, and the output holds no per-module aggregate — [[6b5ac61105f0]]

### S8: Bootstrap and steady state with the first real snapshot

- [[409ffe88cee5]]
- [[dfa58d950da8]]
- **When** `runDiff(tmpdir)` is called — [[d487fc9c4fa5]]
- **And** the plan + adapter + ingest cycle runs against that diff (simulated by writing a complete-status receipts file and invoking [[3589714e50f8]]) — [[795e018079ca]]
- **And** `alpha/test_comp1.md` and `alpha/arch_comp1.md` are modified — [[058878c0beb8]], [[c986698804e3]]
- **And** `runDiff(tmpdir)` is called again (against the ingest-written snapshot) — [[04edea14fb5f]]
- **And** another simulated complete ingest runs — [[04edea14fb5f]]
- **And** `runDiff(tmpdir)` is called once more — [[d487fc9c4fa5]]
- **Then** the first diff reports the full spec as added — [[4d710e7368c9]]
- **And** the second diff reports exactly two modified leaves — [[a55790ec5983]]
- **And** the third diff reports zero changes (round trip) — [[ec7590d82318]]

### S11: The removal-name sweep over surviving names

- [[e790e5ff497f]]
- [[324a2bd0d521]]
- **When** `runDiff(tmpdir)` is called on each — [[324a2bd0d521]]
- **Then** both variants report a `surviving_name` error naming the removed node — [[af5606a0d986]], [[324a2bd0d521]]

### S9: A unit edit's reach

- [[182c24844595]]
- **When** the Comp1-owned statement's text is edited and `runDiff(tmpdir, "--json")` is called — [[182c24844595]], [[d487fc9c4fa5]]
- **Then** the changes are exactly two modified leaves — the unit and Comp1 — the errors array is empty and the exit code is 0 — [[182c24844595]], [[cb5cccda6d8f]]

### S10: Change completeness over units

- [[0a8bac47bc2f]]
- **When** the requirement-owned statement's text is edited with `arch_comp1.md` left unchanged, and `runDiff(tmpdir, "--json")` is called; then `arch_comp1.md` is given a real edit and the diff is run again — [[0a8bac47bc2f]], [[d487fc9c4fa5]]
- **Then** the first run reports the unit and the requirement modified and exits 2 with one `incomplete_change` error naming the requirement and Comp1 — [[26189911bf88]], [[865d8562ea7e]]
- **And** the second run reports Comp1 modified as well, with an empty errors array, and exits 0 — [[cb5cccda6d8f]]

## Edge Cases

### E1: An input failure on a directory without `project.json`

- [[f233757b68ac]]
- **When** `runDiff(badDir)` is called — [[f233757b68ac]]
- **Then** exit code is non-zero (1) — [[f233757b68ac]]
- **And** stderr contains an error message about the missing `project.json` — [[f233757b68ac]]

### E2: A broken project with a corrupted snapshot

- [[01dd945a7ab9]]
- **When** `runDiff(tmpdir)` is called — [[01dd945a7ab9]]
- **Then** exit code is non-zero — [[01dd945a7ab9]]
- **And** stderr reports a snapshot parse error with the file path and names [[c318df455dcc]] — [[01dd945a7ab9]], [[0e26137f1adc]]

### E2b: A malformed profile

- [[f14aafd51fa2]]
- **When** `runDiff(tmpdir)` is called — [[f14aafd51fa2]]
- **Then** exit code is 1 — [[f14aafd51fa2]]
- **And** stderr carries one error naming the profile file, and stdout carries no diff report — [[f14aafd51fa2]]

### E3: The spec directory when none is given

- **When** `runDiff()` is called with no directory argument — [[0938eeee22a3]]
- **Then** it resolves `spec/` beneath the current working directory as the spec root — [[0938eeee22a3]]

### E4: Pipeable output and diagnostics

- [[e20809e29f26]]
- [[94cb48ceed4f]]
- **When** `runDiff(tmpdir, "--json")` is called — [[4df076fa2cd2]]
- **Then** stdout contains only the JSON payload, no ANSI color codes or interactive formatting — [[e20809e29f26]], [[4df076fa2cd2]]
- **And** any progress or diagnostic message appears on stderr — [[94cb48ceed4f]]

### E5: Exit without errors, changes and exit with errors

- [[2ae11577bf64]]
- **When** `runDiff(tmpdir)` is called and there are changes but the `errors` array is empty — [[2ae11577bf64]]
- **Then** exit code is 0 — [[cb5cccda6d8f]]
- **When** `runDiff(tmpdir)` is called and there are no changes — [[cb5cccda6d8f]]
- **Then** exit code is 0 — [[cb5cccda6d8f]]
- **When** `runDiff(tmpdir)` is called and the `errors` array is non-empty — [[26189911bf88]]
- **Then** exit code is 2 — [[26189911bf88]]
- **And** the full diff (changes + errors) is still emitted on stdout — [[70cabf369f77]]
- **And** the text output renders each finding under an `error(s):` heading with each line prefixed `error:` — never `warning:` — [[3d02e1f880cf]], [[3aca09cc9693]]

### E6: The errors array, the text label and one terminology

- **When** `runDiff(tmpdir, "--json")` is called — [[d487fc9c4fa5]], [[4df076fa2cd2]]
- **Then** the JSON output has a top-level `errors` array (never `warnings`) — [[52058c700062]], [[3aca09cc9693]]
- **And** each entry has `type`, `message`, `path`, `related` fields — [[52058c700062]], [[384b8b5941c0]]
- **And** the corresponding text output (a separate run without `--json`) labels the same entries with `error:`, not `warning:` — [[3d02e1f880cf]], [[3aca09cc9693]]

### E7: An uninitialised directory and a read command's refusal

- [[c6b5c7d3a6d9]]
- [[88892acff9b3]]
- **When** `runDiff(tmpdir)` is called — [[c6b5c7d3a6d9]]
- **Then** the exit code is the not-a-spex-project code, distinct from 1 and 2 — [[c6b5c7d3a6d9]]
- **And** stderr names [[063aeb01cdfe]] — [[c6b5c7d3a6d9]]
- **And** nothing is reported as added — [[88892acff9b3]]
- **And** no file is written beneath `tmpdir` — [[88892acff9b3]]
