# Render command tests

## Setup

- [[ee8f683827e6]]
- [[981e7622a689]]
- [[f6afe0e00bef]]
- [[0a5a4902aef4]]
- [[e6faae6fc786]]
- [[cdac347d2649]]
- [[b3d87ffd377c]]
- [[875e6977c91f]]
- [[20d310b383e0]]
- [[701f747544bc]]
- [[035f8c954fd4]]
- [[411dde2b6884]]
- [[e7e9d0f05571]]

## Scenarios

### S1: Default format

- On a valid spec directory, run `spex render --spec-dir <dir>` with no `--format` flag, read the exit code and look at how stdout starts. — [[479604f50fe2]], [[974ac585c2b0]], [[dab185b6a75f]], [[bc37fc8a8edf]]
- Compare the content of stdout with that of `spex render --spec-dir <dir> --format markdown`. — [[479604f50fe2]]

### S2: Explicit markdown format

- On a valid spec directory, run `spex render --spec-dir <dir> --format markdown`, read the exit code and stderr, and look in stdout for the project heading, the project requirements, the sections of each module, the content of the `arch_*.md` and `flow_*.md` files, and the test sections. — [[974ac585c2b0]], [[2af176695f9b]], [[f56b5326e7ff]], [[bc37fc8a8edf]], [[6e8401267506]]

### S3: DOT format

- On a valid spec directory, run `spex render --spec-dir <dir> --format dot`, read the exit code and stderr, and look at how stdout starts and ends. — [[974ac585c2b0]], [[2af176695f9b]], [[675a441fd44d]]
- Search stdout for `subgraph cluster_alpha` and `subgraph cluster_beta`. — [[46f03d498db0]], [[3b57a0daa3ea]]

### S3b: Declared shapes and edge labels in DOT

- On the fixture of the setup, run `spex render --spec-dir <dir> --format dot`, read the exit code, and read in stdout the shape of each module, each module requirement, each component and the data flow, and the label of every node. — [[f6afe0e00bef]], [[cdac347d2649]], [[974ac585c2b0]], [[3db31c3a3a38]], [[93587e518550]], [[675728cae14f]], [[504b9cb29588]], [[91abbc5918c4]]
- Compare the edges in stdout with the declared relationships, and read the label of every edge and the line style of the `implements`, `requires_module`, `uses` and `preq_id` edges. — [[b3fcf5e855f4]], [[9c2c3cbd5729]], [[fc76df22007d]], [[6867a8b4e4fd]], [[fdf679919a93]]
- Count the occurrences of `rankdir=LR` in stdout and look where it stands. — [[d74ee854c51c]]

### S4: JSON format

- [[4e19e1c3b9f2]]
- On a valid spec directory, run `spex render --spec-dir <dir> --format json`, read the exit code and stderr, and parse stdout. — [[974ac585c2b0]], [[2af176695f9b]], [[4e19e1c3b9f2]]
- Look in the parsed JSON for the top-level `nodes` and `edges` arrays, and in `nodes` for project, module, requirement, component, `data_flow` and `test_section` entries. — [[26a6dd133059]], [[34c3a444acb0]]

### S5: Output on stdout only

- On a valid spec directory, run `spex render --spec-dir <dir> --format json`, read stdout, and compare the files of the spec directory and of the working directory before and after the run. — [[483184c0a45b]]

### S6: Piping to downstream tools

- On a valid spec directory, run `spex render --spec-dir <dir> --format json | jq '.nodes | length'` in a shell: the pipeline completes with exit code 0, and its output is a single integer, the total node count. — [[4e19e1c3b9f2]], [[483184c0a45b]]
- If graphviz is available, run `spex render --spec-dir <dir> --format dot | dot -Tsvg`: the pipeline completes with exit code 0, and its output is valid SVG. — [[675a441fd44d]], [[483184c0a45b]]

### S7: Positional argument

- To check the positional form of the directory, run `spex render /tmp/test-spec` with a valid spec directory at `/tmp/test-spec`, and read the exit code and stdout. — [[ef86c956c882]], [[974ac585c2b0]], [[717e507024ad]]

### S8: Current directory as spec root

- In a working directory that is a valid spec root, one that contains `project.json` and module subdirectories, run `spex render --spec-dir .`, and read the exit code and stdout. — [[ef86c956c882]], [[974ac585c2b0]], [[483184c0a45b]]

### S9: Repeated markdown output

- [[d2ca2da628ec]]
- On a valid spec directory, run `spex render --spec-dir <dir> --format markdown` twice and compare the two outputs byte for byte. — [[d2ca2da628ec]]

### S10: Repeated JSON output

- On a valid spec directory, run `spex render --spec-dir <dir> --format json` twice, compare the two outputs byte for byte, and compare the order of the nodes and of the edges with the declarations. — [[34c3a444acb0]]

### S11: Slim JSON

- On a valid spec directory, run `spex render --spec-dir <dir> --format json --slim`, read the exit code, parse stdout, look for an `edges` key in the document and for a `content` or a `description` key on each node, and search the output for the text of the content leaves. — [[974ac585c2b0]], [[4e19e1c3b9f2]], [[6947bacd78b0]], [[c5bcf023a709]]
- Look at the `nodes` array of the document: it is non-empty. — [[aaba762bfa81]]
- Render the same spec with `--format json` alone and compare the sizes: the slim output is strictly smaller. — [[f7e7cc08bb9a]]

### S12: Migrated baseline and its golden file

- Over the baseline fixture, run `spex render --spec-dir <fixture> --format markdown`, read the exit code, and compare stdout with the golden file byte for byte. — [[b3d87ffd377c]], [[974ac585c2b0]], [[7b14b3ff3527]]
- Look in the output for link syntax, and read the leaf items and their order, the steps, the links inside sentences, what follows each requirement, where the units of each api stand, and the trailing lists of the rationales. — [[bfc175d6a41f]], [[99854b2a0693]], [[7add8ddc5a13]], [[53788bb2d38b]], [[2fee600a489a]]

### S13: Unmigrated spec

- On the multi-module fixture of the setup, run `spex render --spec-dir <dir> --format markdown`, and compare stdout byte for byte with what the binary that predates units writes for the same fixture. — [[981e7622a689]], [[1aee04bc159d]]

### S14: Units in JSON and DOT

- Over the baseline fixture of S12, run `spex render --format json`, `spex render --format json --slim` and `spex render --format dot`, and read the exit code of each. — [[b3d87ffd377c]], [[974ac585c2b0]]
- Look up every unit in the JSON graph and read the type, the kind, the text and the edges of its node; look up every unit in the slim table and read its fields; search the DOT output for units and for edges to them. — [[dee39181c766]], [[c5bcf023a709]], [[aaba762bfa81]], [[b7318e2f80e9]]

## Edge Cases

### E1: Invalid format

- [[4d493387c01d]]
- On a valid spec directory, run `spex render --spec-dir <dir> --format xml`, and read the exit code, stdout and the message on stderr. — [[0eeee02bb77a]], [[974ac585c2b0]], [[717e507024ad]], [[4d493387c01d]]

### E2: Non-existent spec directory

- [[d595b9ce054f]]
- While the path `/tmp/nonexistent-spec-dir` does not exist, run `spex render --spec-dir /tmp/nonexistent-spec-dir`, and read the exit code, stdout and the message on stderr. — [[974ac585c2b0]], [[717e507024ad]], [[d595b9ce054f]]

### E3: Spec directory without its project file

- On a directory that exists but contains no `project.json`, run `spex render --spec-dir <dir>`, and read the exit code, stdout and the message on stderr. — [[974ac585c2b0]], [[717e507024ad]], [[d595b9ce054f]]

### E4: Broken content reference

- On a spec where a component references `arch_missing.md`, which does not exist on disk, run `spex render --spec-dir <dir>`, and read the exit code, stdout and the message on stderr. — [[974ac585c2b0]], [[717e507024ad]], [[99f65372d03c]]

### E5: Large spec

- On a spec with 15 modules, each with 8 components whose content leaves average 2KB each, run `spex render --spec-dir <dir> --format json`, and look in the output for all modules, components and content: the command completes within 2 seconds, and memory usage stays reasonable, with no unbounded buffering. — [[fbaa42119089]]

### E6: Separation of stderr and stdout

- On a spec with a validation warning, for example a component with no `implements` edges, run `spex render --spec-dir <dir> --format markdown`, read stdout, and look on stderr for any warnings or diagnostics. — [[483184c0a45b]]

### E7: Exit codes

- Run [[2c08890a5e56]] on various inputs, and read the exit code, stdout and stderr of each run. — [[974ac585c2b0]], [[717e507024ad]]

### E8: Empty format value

- [[78c08fd13ec5]]
- On a valid spec directory, run `spex render --spec-dir <dir> --format ""`, and read the exit code, stdout and stderr. — [[78c08fd13ec5]]

### E9: Help flag

- [[454aa91294aa]]
- On the fixture of the setup, run `spex render --help`, and read the exit code and the output. — [[ee8f683827e6]], [[981e7622a689]], [[875e6977c91f]], [[454aa91294aa]]

### E10: Slim flag with another format

- On a valid spec directory, so that the refusal is attributable to the flag combination alone and cannot be a read failure wearing the wrong message, run `spex render --spec-dir <dir> --format markdown --slim`, and again with `--format dot --slim`, and read the exit code and the error message of both. — [[0eeee02bb77a]], [[974ac585c2b0]], [[717e507024ad]]
