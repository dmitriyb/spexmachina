# Format conformance tests

## Setup

- [[5968518fda1a]]
- [[2c9aa4646ada]]
- [[c5033d01d456]]
- [[e97796316ea3]]
- [[9f378c929c37]]
- [[dd6d7f34e832]]
- [[ca82717514dd]]

## Scenarios

### F1: The good trees

- Run [[528f91e5fb7d]] over the baseline pair and over the synthetic good copy, and read the exit status, `valid` and the `format` entries of each run; the other checks raise no entry. — [[9ee8a5a53620]], [[3402cce23817]], [[61f44569d179]]
- Find the near-duplicate notes of the baseline pair, if there are any, in its report, and read the exit status of that run beside them. — [[038855608f30]], [[7c5257f55450]], [[61f44569d179]]

### F2: Text and link rules

- Run [[528f91e5fb7d]] over each synthetic bad copy for the text and link rules, read the exit status, count the `format` entries, which is exactly one, and compare the `path` and the `message` of that entry with the defect that the copy plants. — [[ca82717514dd]], [[0bf49741be81]]
- The copy for `dangling` holds a leaf item that names no node. — [[d077dfc25d91]]
- The copy for `label` holds a link to a term that carries a label other than the term's. — [[2bc53c04a02a]]
- The copy for `retired` holds a term's retired form in a unit's text outside a link or a code span. — [[248423ea139e]]
- The copy for `path` holds `spec/alpha/claims.json` written bare in a unit's text. — [[06e67ee10b7f]]
- The copies for `unlinked` hold a component's name in a unit's text outside a link, and a `CamelCase` word that names nothing. — [[a98e5cf13e33]]
- The copy for `collision` holds a component named after another node's retired form. — [[2899d96f20c3]]
- The copy for `exitvalue` holds two project exit codes that share one value. — [[62b9d8c32135]]
- The copy for `duplicate` holds one unit id declared in the units files of two modules. — [[3d0a9e3850b1]]
- Write the same defects inside a code span, and inside the text of a `data` unit, run [[528f91e5fb7d]] again and look for a `format` entry. — [[2fd0c665875b]], [[d6b2271664ea]]

### F3: Unit, leaf and reach rules

- Run [[528f91e5fb7d]] over each synthetic bad copy for the unit, leaf and reach rules, read the exit status, count the `format` entries, which is exactly one, and compare the `path` and the `message` of that entry with the defect that the copy plants. — [[ca82717514dd]], [[0bf49741be81]]
- The copies for `owner` hold a unit with no `owner`, a unit whose `owner` names no node, and a unit in the units file of `alpha` that is owned by a component of `beta`. — [[32276db3d020]]
- The copies for `fields` that concern the kind of a unit hold a `data` unit without `lang`, a `term` without `label`, a project `exit_code` without `value`, and a statement that carries `lang`. — [[d08f89e69443]]
- The copies for `fields` that concern the owner of a unit hold an api-owned unit without `slot`, an api-owned unit with the `slot` `examples`, which the profile does not give the api type, and an `exit_code` owned by a module. — [[b6be3c871ba9]], [[74bd565042d6]]
- The four copies for `order` hold a component-owned unit that its leaf does not list, a component-owned unit that its leaf lists twice, a prose line in the leaf, and a `##` heading outside the sections of the type. — [[f8935b926c7d]], [[62898dacbb32]], [[4cd1f0135f7f]]
- The copy for `inline` holds a statement unit linked inside the sentence of another unit. — [[aab18c6a4605]]
- The copies for `step-ref` hold a step under the `Setup` of a test leaf, and a step that holds no link. — [[f996b79b8d24]]
- The copy for `data-dup` holds two `data` units of `alpha` with one text. — [[17ae1f17327d]]
- The copy for `reach` holds a leaf item in `gamma` that names a unit of `beta`. — [[3eacf34026a2]]
- Give `gamma` a `requires_module` on `beta` in the `reach` copy, run [[528f91e5fb7d]] again, and read the exit status and the entries of the report. — [[3eacf34026a2]], [[61f44569d179]]
- Have a leaf item in `gamma` name a project unit, run [[528f91e5fb7d]] both before and after `gamma` requires `beta`, and look in each report for a `format` entry about that item. — [[664fd7bc7244]]

## Edge Cases

### F4: A module without a units file

- Add to the synthetic good copy a fourth module that carries no units file and whose arch leaf holds a bare path, an unlinked `CamelCase` word and a link with display text. — [[f309eebb5793]]
- Run [[528f91e5fb7d]] over this copy, which exits 0, and over this repository's own unmigrated spec, read the exit status of both runs, and search both reports for a `format` entry. — [[f309eebb5793]]

### F5: The near-duplicate report

- Take the synthetic good copy with two statements in `alpha` that share all but one word, and run [[528f91e5fb7d]] once with the similarity threshold of the profile below their Jaccard and once with it above. — [[038855608f30]]
- Read the exit status of both runs. — [[7c5257f55450]], [[61f44569d179]]
- Look in the notes of the first run for the pair and the pair count of `alpha`; the second run carries no notes. — [[038855608f30]]
