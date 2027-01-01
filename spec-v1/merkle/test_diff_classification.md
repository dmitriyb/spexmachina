# Diff and classification tests

## Setup

- [[e994e6fb9499]]
- [[8731bd85d423]]
- [[3b6fc4b7429c]]
- [[f510e24d8aa8]]
- [[331685d8a765]]

## Scenarios

### S14: Diff then Classify end-to-end integration

- [[0851952d4ba8]]
- In the current tree, change the hash of alpha's `test_section` leaf (`TEST1_HASH`) and the hash of beta's component leaf (`COMP1_HASH`), and add a new module gamma, which the snapshot tree does not have, with its `meta/<GAMMA_HASH>` envelope leaf. — [[331685d8a765]]
- Call `Diff(current, snapshot)`, then call `Classify(changes, ModuleNames(current), defaultProfile)` on the result. — [[7cd6f14948f4]], [[d66a5edeb30b]]
- Read the impact level of the change of alpha's `test_section` leaf. — [[6a0fceb29a55]]
- Read the impact level of the change of beta's component leaf. — [[2faf61908128]]
- Read the impact level of gamma's envelope change. — [[39cd56122f86]]

## Edge Cases

### E2: Added leaf in new module

- Take a snapshot with the modules alpha and beta, and a current tree that adds a new module gamma with its `meta/<GAMMA_HASH>` envelope leaf and a component leaf. — [[331685d8a765]]
- Call `Diff`, then `Classify`. — [[7cd6f14948f4]], [[d66a5edeb30b]]
- Check gamma's envelope change as in S14, then read the impact level of gamma's component change, and compare its `Module` with `"gamma"`. — [[39cd56122f86]], [[2faf61908128]], [[f5c07b1c7b38]]

### E3: Removed entire module

- Take a snapshot with the modules alpha and beta, and a current tree that has only alpha, with beta entirely removed. — [[331685d8a765]]
- Call `Diff`, then `Classify`. — [[7cd6f14948f4]], [[d66a5edeb30b]]
- Look for a change for each of beta's nodes and read its kind. — [[f5f74367a410]]
- Read the impact level of the removal of beta's `meta/<BETA_HASH>` envelope leaf. — [[39cd56122f86]]
