# Obligation tests

## Setup

- [[af41a6034b4c]]
- [[2dc71b9dddcb]]
- [[5b816249ce4c]]
- [[3721f73f2082]]
- [[85f3b3648e2c]]
- [[76539e7265e2]]

## Scenarios

### O1: An added requirement

- Over the fixture, where `Comp1` implements `R1` and nothing implements anything else, run [[e4ce2bde9c43]] with type `requirement`, module `alpha`, name `R2`, type field `functional` and `preq_id` `P1`, and read the exit status and stdout. — [[b18e8336febd]], [[0bee983505b3]]
- Look in the `obligations` array on stdout for one entry and no other, the `incomplete_change` for `requirement R2 (…) added but not implemented by any component`. — [[0bee983505b3]]
- Run [[d487fc9c4fa5]] with `--json` afterwards, look for that same entry and for any other error, and read the change of the module's `meta` leaf too. — [[e0aa98972281]], [[2a47376f20be]]

### O2: An edge edit without a requirement change

- Over the fixture, run [[b0aa34fa5593]] with source `Comp2`, field `implements` and target `R1`, and read the exit status and stdout. — [[b18e8336febd]], [[0bee983505b3]]
- Look in the `obligations` array for the leaves of `Comp1` and `Comp2`, which are every component in `alpha`, and compare the two entries with those that [[d487fc9c4fa5]] with `--json` reports. — [[2a47376f20be]], [[e0aa98972281]]

### O3: A second command without a fresh snapshot

- Over the fixture after O1, with no snapshot taken between, run [[b0aa34fa5593]] with source `Comp2`, field `implements` and target `R2`, and read the exit status and stdout. — [[b18e8336febd]], [[0bee983505b3]]
- Look in the command's `obligations` array for the leaves of `Comp1` and `Comp2`, as in O2, because the before-state already holds `R2` from O1 and in this command's own diff only the module's `meta` leaf moved. — [[91c9675f6b59]], [[2a47376f20be]]
- Run [[d487fc9c4fa5]] with `--json` against the snapshot from before O1, a cumulative diff in which `R2` is an added requirement, so that the whole-module sweep is suppressed and the requirement rules apply: it reports one entry, `requirement R2 (…) added but component Comp2 content leaf unchanged`; look for any entry for `Comp1`. — [[d2c89c95f8e7]]
- Compare the two completeness lists, which part here, where a second command runs without a fresh snapshot, and look in both for the `not implemented` obligation of O1, which the edge from `Comp2` to `R2` closed. — [[d2c89c95f8e7]], [[e0aa98972281]]

### O4: A duplicate name

- Over the fixture, run [[e4ce2bde9c43]] with type `component`, module `alpha` and name `Comp1`, which is a duplicate; read the exit status, and compare the files of the tree with the fixture. — [[bbc931ebce68]], [[054aad550ebf]], [[7329da3c3ec3]]
- Look in the error document for the message of the validator's `id` check for the duplicate, and read the `fix`. — [[fb87757ee8d2]], [[37c5deee1a78]], [[9992bba8a93f]]
- Write the duplicate entry by hand into the parity copy, run [[528f91e5fb7d]] over it, and compare the `check` and message of its error with those of the command's refusal. — [[fb87757ee8d2]]

### O5: A project requirement nothing derives from

- Over the fixture, run [[e4ce2bde9c43]] with type `requirement`, no module, name `Unfulfilled`, type field `functional` and priority `1`, a project requirement that nothing derives from; read the exit status and the tree. — [[b18e8336febd]], [[b46fe1e14c79]]
- Run [[528f91e5fb7d]] over the hand copy, and look for its `requirement_coverage` finding in the command's report and in the `errors` array of [[d487fc9c4fa5]] with `--json`. — [[e29dcf19b5f5]], [[bac47d760bd0]]

## Edge Cases

### O6: A valid and a rejected part in one change

- Over the fixture, run [[e4ce2bde9c43]] so that it would both add a valid component and, through a second value on the same invocation, add an entry the schema rejects; read the exit status, and compare the tree with the fixture byte for byte. — [[bbc931ebce68]], [[054aad550ebf]]

### O7: A read command

- Over the fixture, run [[574e8085f3c9]]; read the whole of stdout and the keys of the document on it, and compare the files of the tree with the fixture. — [[59f5c9ed0e0d]], [[dc141cfe93d3]], [[738e732d8c9f]]
