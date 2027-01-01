# Spec reading tests

## Setup

- [[129dc52adc39]]
- [[b685756f72f5]]

## Edge Cases

### S9: declared arrays read through the resolved profile

- Resolve the profile of the S9 fixture first, then call `ReadSpec(specDir)` on its spec directory, look in the returned graph for both endpoint nodes with their ids, names and loaded content, and compare how they are held with how component nodes are held. — [[129dc52adc39]], [[2f6e39834a70]], [[b710bc1c9096]]
- Under the default profile, compare the set of arrays that is read with the arrays that this profile declares. — [[2f6e39834a70]], [[599001276f20]]

### S10: units read and attached to their owners

- Run `spex render --format markdown` over the S10 fixture, read the exit code, and look in the output for the place of every unit's text, that of the requirement's statement, of the term and of the component's statement among them. — [[b685756f72f5]], [[974ac585c2b0]], [[692f8495565f]], [[a0eb769c9354]], [[7add8ddc5a13]], [[99854b2a0693]]
- Run `spex render --format markdown` also over a copy of the S10 fixture whose module `claims.json` is not valid JSON, and read the exit status, the message and stdout. — [[7e9be55aaef8]], [[99f65372d03c]], [[974ac585c2b0]], [[717e507024ad]]
