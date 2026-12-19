# Format conformance tests

## Setup

- [[68172daae820]]
- [[7dbd2c973528]]
- [[765674d74140]]
- [[9d87fed9f4ce]]
- [[99333d215ec0]]
- [[6a7114b771b0]]
- [[3b79fbf625ba]]
- [[8b4a8aaed206]]
- [[7dbd2c973528]]
- [[5550571550b2]]
- [[017e5d10fc32]]
- [[302b93c8a41c]]
- [[c6a632cfdab6]]
- [[b9c79128aac1]]
- [[c048ccd08de6]]

## Scenarios

### F1: checks a valid spec exits 0 and notes alone

- [[a26393fc7da6]]
- [[a59d4dd72bbe]]
- **When** `spex validate` runs over each. — [[a26393fc7da6]], [[a59d4dd72bbe]]
- **Then** each exits 0 with `valid: true` and no entry from any check; the baseline pair's near-duplicate notes, if any, are present (notes leave a run valid). — [[a59d4dd72bbe]]

### F2: checks refusals with their fix for the text and link rules, and verbatim data text

- [[c60b94cbd32b]]
- **When** `spex validate` runs over each. — [[c60b94cbd32b]], [[7dbd2c973528]]
- **Then** each exits 1 with exactly one `format` entry naming that rule and the planted text, and the fix the rule gives — link an existing id or remove the link; write the label; write the current name; put the path in a code span; link the name or declare it; rename one of the two; give the later code its own value; draw a new token. The same defect written inside a code span, or inside a `data` unit's text, is accepted. — [[7dbd2c973528]], [[c60b94cbd32b]]

### F3: checks refusals naming the node for the unit, leaf and reach rules, reach and project units in reach

- [[4e4bdf399150]]
- [[ee9ef226f520]]
- **When** `spex validate` runs over each. — [[4e4bdf399150]], [[ee9ef226f520]], [[7dbd2c973528]]
- **Then** each exits 1 with exactly one `format` entry naming that rule, the node and the fix it gives. The `reach` copy validates once `gamma` gains `requires_module` on `beta`, and a leaf item in `gamma` naming a project unit is accepted throughout. — [[7dbd2c973528]], [[8b4a8aaed206]], [[4e4bdf399150]], [[ee9ef226f520]]

## Edge Cases

### F4: checks only modules with a units file bound and an unmigrated spec unchanged

- [[a8da83cee407]]
- **When** `spex validate` runs over it, and over this repository's own unmigrated spec. — [[a8da83cee407]], [[765674d74140]]
- **Then** both exit 0 with no `format` entry, and every existing leaf, the labelled links included, stays valid. — [[a8da83cee407]], [[765674d74140]]

### F5: checks the near-duplicate notes, their pair count and notes moving nothing

- [[6296981043f0]]
- [[78fe965df9f4]]
- **When** `spex validate` runs over each. — [[6296981043f0]], [[78fe965df9f4]]
- **Then** both exit 0 (notes leave a run valid); the first carries notes naming the pair and `alpha`'s pair count, the second carries none. — [[a59d4dd72bbe]], [[78fe965df9f4]]
