# Merkle command tests

## Setup

- [[c6a9b160922b]]
- [[d33020d4f246]]
- [[ee1dbcf90e1f]]
- [[a2d588a89f57]]
- [[4336e9b78251]]

## Scenarios

### S1: First diff of a freshly initialised project

- [[34a54cb78fa1]]
- [[af4aca8802fb]]
- The full fixture directory is initialised: `.spex/` exists, seeded with the empty-tree snapshot and the empty [[c2674677ac57]]. — [[c00c26c76081]]
- Call `runDiff(tmpdir)`, which exercises [[325f48728e04]], [[dfe1467b7a4b]], [[b2fcd9457a28]], [[cb262b280963]] and [[f1a672216ce9]] end to end, and read the exit status. — [[d13fcad57472]]
- Look in stdout for every spec leaf, `component`, `data_flow`, `test_section`, `requirement` and `meta`, and read its change type. — [[34a54cb78fa1]], [[9e9b0faddd0a]]
- Compare the impact level of every change with its node type. — [[9e7099ae1627]], [[6a0fceb29a55]], [[6da4e2ffd5e5]], [[2faf61908128]], [[88f1c9785482]], [[39cd56122f86]]

### S2: The JSON report

- [[5856404e8aa2]]
- On the full fixture directory, freshly initialised, call `runDiff(tmpdir, "--json")`, read the exit status and parse the whole of stdout as JSON; this validates the flag `--json`, in the bootstrap case too. — [[b28b24496c00]], [[d13fcad57472]]
- Read the keys of the object and, in every entry of the `changes` array, the fields `path`, `type`, `impact`, `module` and `node_type`; for the full snapshot view, match the entries of the array one to one with the leaves of the fixture. — [[49d5edcf622b]], [[5856404e8aa2]], [[70b16052a527]], [[34a54cb78fa1]], [[7cd6f14948f4]]

### S3: An implementation-only change

- On the fixture directory with a snapshot from a previous complete ingest run, append content to `alpha/test_comp1.md` and call `runDiff(tmpdir)`; this is the end-to-end test of the diff pipeline for the most common change type. — [[59d972fcc5a3]], [[6a0fceb29a55]]
- Read the exit status, and in stdout the change type and the impact level of `alpha/test_comp1.md`, shown by this path or by its identity hash; this checks the whole pass through [[dfe1467b7a4b]], [[b2fcd9457a28]], [[cb262b280963]] and [[f1a672216ce9]]. — [[d13fcad57472]], [[529920f78990]], [[6a0fceb29a55]], [[59d972fcc5a3]]
- Look in stdout for any other leaf, and for the surrounding interior nodes, `alpha` and the root. — [[7cd6f14948f4]], [[736ab87cc03e]]

### S4: An architecture change

- On the fixture directory with a snapshot, modify `alpha/arch_comp1.md`, call `runDiff(tmpdir)` and read in stdout the change type and the impact level of `alpha/arch_comp1.md`; this checks [[f1a672216ce9]] as wired through [[c8b958ec310d]]. — [[529920f78990]], [[2faf61908128]], [[db820a3c12a5]]

### S5: A structural change

- On the fixture directory with a snapshot, modify `alpha/module.json`, for example by adding a new component to the JSON, call `runDiff(tmpdir)` and read in stdout the change type and the impact level of the change. — [[529920f78990]], [[39cd56122f86]]

### S6: An explicit snapshot

- [[6bc2d80809d7]]
- With the fixture directory and a snapshot file saved at the custom path `/tmp/custom-snapshot.json`, call `runDiff(tmpdir, "--snapshot", "/tmp/custom-snapshot.json")` and compare the reported changes with the custom snapshot and with the resolved default inside `.spex/`; the run also exercises `Load` of [[b2fcd9457a28]] against a non-default path. — [[4a283ab10aa4]], [[065d1565b68e]]

### S7: Several changes in one module

- [[01de5dcd36be]]
- On the fixture directory with a snapshot, modify both `alpha/test_comp1.md` and `alpha/arch_comp1.md`, call `runDiff(tmpdir, "--json")`, count the entries for the two files in the JSON output, and compare the `module` field of each with the module name of `alpha`. — [[9e7099ae1627]], [[7cd6f14948f4]], [[f5c07b1c7b38]], [[5856404e8aa2]]
- Read `summary.by_impact`, which counts one `impl_only` and one `arch_impl`, and look through the output for a per-module aggregate. — [[01de5dcd36be]]

### S8: Bootstrap and steady state

- Take the first diff of S1, on the freshly initialised fixture directory, as the beginning of the complete usage cycle of the module's CLI surface, bootstrap and then steady state, run through diff alone. — [[34a54cb78fa1]]
- Run the cycle of plan, adapter and ingest against that diff, simulated by writing a receipts file with the status `complete` and invoking [[3589714e50f8]]. — [[af4aca8802fb]]
- Modify `alpha/test_comp1.md` and `alpha/arch_comp1.md`, call `runDiff(tmpdir)` again, now against the snapshot that ingest wrote, and read the number of changes, which is exactly two, and the change type of each. — [[529920f78990]]
- Run another simulated complete ingest, call `runDiff(tmpdir)` once more and count the changes of this third diff: it reports zero, with no phantom changes, because the snapshot now matches the current state. The scenario proves that diff, then ingest, then diff converges, and that bootstrap and steady state share the same component composition. — [[7cd6f14948f4]], [[59d972fcc5a3]]

### S11: Removed names of name-declarable types

- [[6bace7647027]]
- In the first variant, take the fixture directory with a snapshot and remove one component from `alpha/module.json` while the prose of another leaf still names it. — [[6bace7647027]], [[5f959c6e10d5]]
- In the second variant, with a `spec/profile.json` that declares an `endpoint` type marked name-declarable, take the same shape with a removed endpoint that the prose of another leaf still names. — [[6bace7647027]], [[f6ecc8104e99]]
- Call `runDiff(tmpdir)` on each variant and read which errors are reported and which node each of them names. — [[6bace7647027]], [[f6ecc8104e99]]

### S9: An edit of a component's unit

- Take the fixture directory at `spec_version` 2 with `alpha/claims.json` holding two statements, one owned by an `alpha` requirement that Comp1 implements and one owned by Comp1 and listed in `arch_comp1.md`, initialised with a snapshot taken after both existed. — [[4164cf13da80]], [[335abb810364]]
- Edit the text of the statement that Comp1 owns and call `runDiff(tmpdir, "--json")`; read the change type of the unit and of Comp1, look for any other leaf in the list of changes, and read the `errors` array, which is empty, and the exit status. Together with S10, this scenario proves how the rule of change completeness reaches units. — [[4164cf13da80]], [[e9b694af55fe]], [[529920f78990]], [[d13fcad57472]], [[88969e08d896]]

### S10: An edit of a requirement's unit

- [[88969e08d896]]
- On the fixture and snapshot of S9, edit the text of the statement that the requirement owns, leave `arch_comp1.md` unchanged and call `runDiff(tmpdir, "--json")`; read the change type of the unit and of the requirement and the exit status, count the `incomplete_change` entries of the `errors` array, and compare the names in the message with the requirement and Comp1. — [[88969e08d896]], [[e9be73ad66ac]], [[a161de5ab6bc]], [[f80710e6011e]], [[8e8b7f5e43c7]]
- Give `arch_comp1.md` a real edit and run the diff again; read the change type of Comp1 beside the unit and the requirement, the `errors` array and the exit status. — [[529920f78990]], [[e9be73ad66ac]], [[d13fcad57472]]

## Edge Cases

### E1: An invalid spec directory

- Call `runDiff(badDir)` on a directory that does not contain `project.json` and read the exit status and stderr. — [[d1c39b1f4acf]]

### E2: A corrupted snapshot

- [[9e6e3104778a]]
- On an initialised project whose own snapshot file contains invalid JSON, call `runDiff(tmpdir)` and read stderr and the exit status, which is that of the pre-flight's refusal and not 1. — [[7d02ac7b8f1d]], [[9e6e3104778a]]

### E2b: A malformed profile

- On an initialised project whose `spec/profile.json` is malformed, by unparseable JSON or by a declaration that the profile validation rejects, call `runDiff(tmpdir)` and read the exit status, stderr and stdout. — [[592ec809e21e]]

### E3: No directory argument

- [[342cf96e6d16]]
- With the fixture spec root as the working directory, call `runDiff()` with no directory argument and read which directory is taken as the spec root. — [[342cf96e6d16]]

### E4: Pipeable output

- [[70b16052a527]]
- On the fixture directory with a snapshot, call `runDiff(tmpdir, "--json")`, parse the whole of stdout as JSON, look in it for ANSI color codes and interactive formatting, and read on which stream any progress or diagnostic message appears. — [[70b16052a527]]

### E5: Exit codes

- On a valid spec directory with a snapshot, call `runDiff(tmpdir)` when there are changes but no errors of [[de3309dfbd3c]], and read the exit status. — [[d13fcad57472]]
- On the same directory, call `runDiff(tmpdir)` when there are no changes, and read the exit status. — [[d13fcad57472]]
- On the same directory, call `runDiff(tmpdir)` when the diff includes any error of [[de3309dfbd3c]], that is, when the `errors` array is non-empty; read the exit status, the changes and the errors on stdout, and in the text output the heading over the findings. — [[8e8b7f5e43c7]], [[4ebb0bf520c8]]

### E6: Error labels in both formats

- [[4af1e6eee15d]]
- On a valid spec directory and a snapshot, with at least one edit that triggers a finding of [[de3309dfbd3c]], for example a requirement leaf modified without a change in the content of its implementing component, call `runDiff(tmpdir, "--json")`; read the name of the top-level array of findings and the names of the fields in each entry. — [[a161de5ab6bc]], [[f80710e6011e]], [[e9be73ad66ac]]
- In a separate run without `--json`, read the label at the beginning of each line of the same entries in the text output; the two runs lock the terminology contract against a later drift in either format. — [[a161de5ab6bc]]

### E7: An uninitialised directory

- [[fd87f176e325]]
- [[c834dc9f4bc5]]
- On a fixture directory that was never initialised, with no `.spex/`, call `runDiff(tmpdir)` and read the exit status, the command that stderr names, and whether any leaf is listed; this check can actually fail. — [[7d02ac7b8f1d]], [[fd87f176e325]], [[34a54cb78fa1]]
