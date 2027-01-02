# CI and Spec Gate Tests

## Setup

- [[65faa7ef6933]]
- [[fab32a285516]]
- [[59fefb253302]]
- [[5f859a790ad1]]
- [[28cd1737f4d0]]
- [[d399eb63c057]]

## Scenarios

### Trigger tiers

- Open the pull request and read the job list of its run, the race detector included in the search. — [[59e0af21097c]], [[34ef128fecb7]]
- Merge the pull request and read the jobs and the race step of the run on main. — [[34ef128fecb7]]
- After the nightly schedule has fired, compare the fuzz targets that the log of the fuzz workflow shows with the fuzz functions in the tree and with the workflow file. — [[7865cbdfe244]], [[17052af5a66d]]
- Add a new fuzz function to any package, run the unedited fuzz workflow again and search its log for the new target. — [[17052af5a66d]]
- Push the README-only branch and look for a runner on either workflow, that of the pull-request tier and that of the main tier. — [[2c0624873cd3]]
- Push a second commit to the open pull request while jobs of its first run are in progress, and read the state of those jobs. — [[9f2dda293ea4]]

### Spec gate verdicts

- Read the steps of the gate job in their order, and how the job takes the output and the exit status of [[d487fc9c4fa5]]. — [[d399eb63c057]], [[74645376539d]], [[ce18e7e108d0]], [[49152cc40645]]
- Open a pull request whose spec tree is clean, on which [[528f91e5fb7d]] passes, and read the exit status of [[d487fc9c4fa5]] and the colour of the check. — [[ba53ac15f3d0]], [[c9dc0bf41e07]]
- Open a pull request that introduces a completeness error, for example a requirement added with no implementing component, and read the exit status of [[d487fc9c4fa5]], the job log and the colour of the check. — [[6767994f19f2]]
- Open a pull request that breaks the tree itself with an unparseable `module.json`, and read the exit status of [[d487fc9c4fa5]], its stdout, the message of the job and the colour of the check. — [[ca07eb445089]], [[fd235481aa23]]
- With the branch-protection rule in place, try to merge each pull request whose check is red from the `github` UI and from the API. — [[2d961702c177]]

## Edge Cases

- Open a pull request that changes only the spec, with no Go change, and look for the gate job in its run. — [[054a3ecc20f4]], [[59e0af21097c]]
- Let [[528f91e5fb7d]] report `valid` with a non-zero finding count, and read the result of the gate job. — [[c9dc0bf41e07]], [[2a03de482d33]]
- Open a pull request whose spec declares a `derivation: pending` requirement, search the job log for the `pending_derivation` note and read the colour of the check. — [[e654d6f53908]], [[d66206cb3a63]]
