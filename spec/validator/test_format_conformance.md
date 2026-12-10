# Format conformance tests

Acceptance scenarios for [[6391fca96e9c|FormatChecker]] as `spex validate` drives it: each format v1 rule accepting a conforming tree and refusing a broken copy with its fix, and an unmigrated spec left exactly as it was.

## Setup

- Two fixture families, committed under `validator/testdata/`. The baseline pair is the lifecycle and adapters modules written as owned, ordered units, at `spec_version` 2, with a project units file holding the exit codes. The synthetic family is a three-module tree — `alpha` requiring `beta`, `gamma` requiring neither — in a good copy and one bad copy per rule, each bad copy planting exactly one defect into the good one.
- Every scenario runs `spex validate --spec-dir <fixture>` and reads the JSON report on stdout. "Refused" means exit 1 with an entry whose `check` is `format`, whose `path` names the units file or leaf at fault, and whose `message` opens with the rule's name, quotes the offending text and ends with the fix; "accepted" means no `format` entry.
- Each scenario is written failing against the binary that predates the check first.

## Scenarios

### F1: The good trees validate with zero errors

**Given** the baseline pair and the synthetic good copy.
**When** `spex validate` runs over each.
**Then** each exits 0 with `valid: true` and no entry from any check; the baseline pair's near-duplicate notes, if any, are present and move nothing.

### F2: Text and link rules refuse their planted defects

**Given** the synthetic bad copies for the text and link rules: a leaf item naming no node (`dangling`); a link to a term carrying a label other than the term's (`label`); a term's retired form in a unit's text outside a link or code span (`retired`); `spec/alpha/claims.json` written bare in a unit's text (`path`); a component's name in a unit's text outside a link, and a CamelCase word naming nothing (`unlinked`); a component named after another node's retired form (`collision`); two project exit codes sharing one value (`exitvalue`); one unit id declared in two modules' units files (`duplicate`).
**When** `spex validate` runs over each.
**Then** each exits 1 with exactly one `format` entry naming that rule and the planted text, and the fix the rule gives — link an existing id or remove the link; write the label; write the current name; put the path in a code span; link the name or declare it; rename one of the two; give the later code its own value; draw a new token. The same defect written inside a code span, or inside a `data` unit's text, is accepted.

### F3: Unit, leaf and reach rules refuse their planted defects

**Given** the synthetic bad copies for the structural rules: a unit with no `owner`, one whose `owner` names no node, and one in `alpha`'s units file owned by a component of `beta` (`owner`); a `data` unit without `lang`, a `term` without `label`, a project `exit_code` without `value`, a statement carrying `lang`, an api-owned unit without `slot`, one with `slot` `examples` the profile does not give the api type, and an `exit_code` owned by a module (`fields`); a component-owned unit its leaf does not list, a second copy listing it twice, a third with a prose line in the leaf, a fourth with a `##` heading outside the type's sections (`order`); a statement unit linked inside the sentence of another unit (`inline`); a step under a test leaf's `Setup` and a step holding no link (`step-ref`); two `data` units of `alpha` with one text (`data-dup`); a leaf item in `gamma` naming a unit of `beta` (`reach`).
**When** `spex validate` runs over each.
**Then** each exits 1 with exactly one `format` entry naming that rule, the node and the fix it gives. The `reach` copy validates once `gamma` gains `requires_module` on `beta`, and a leaf item in `gamma` naming a project unit is accepted throughout.

## Edge Cases

### F4: A module without a units file is not read

**Given** the synthetic good copy plus a fourth module carrying no units file, whose arch leaf holds a bare path, an unlinked CamelCase word and a link with display text.
**When** `spex validate` runs over it, and over this repository's own unmigrated spec.
**Then** both exit 0 with no `format` entry: the check binds only modules with a units file, and every existing leaf, the labelled links included, stays valid.

### F5: The near-duplicate report refuses nothing

**Given** the synthetic good copy with two statements in `alpha` sharing all but one word, run once with the profile's similarity threshold below their Jaccard and once above it.
**When** `spex validate` runs over each.
**Then** both exit 0; the first carries notes naming the pair and `alpha`'s pair count, the second carries none.
