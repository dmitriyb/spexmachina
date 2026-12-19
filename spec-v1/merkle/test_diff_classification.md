# Diff and classification tests

## Setup

- [[cd929e7ced91]]
- [[cc82a78416e8]]
- [[a55790ec5983]]
- [[be52d53be15a]]
- [[c00645fa7d6a]]
- [[08876d7109af]]
- [[57ce620eba13]]
- [[de42051ba8b9]]
- [[76feaa78d3c9]]
- [[61c85c9e496c]]
- [[06a2a9479522]]
- [[a7b368f0581c]]

### **Snapshot tree** (the "before" state)

- [[eb5387a57d37]]

## Scenarios

### S14: `Diff` then `Classify` on one mutated tree

- **When** `Diff(current, snapshot)` is called, then `Classify(changes, ModuleNames(current), defaultProfile)` is called on the result — [[d2a6416345e0]]
- **Then** the test_section change, the component change and gamma's envelope change carry the levels impl_only, arch_impl and structural — [[058878c0beb8]], [[c986698804e3]], [[08a0629535ed]]
- **And** each classified change is the diff change returned in order, its level read from the node metadata it carries (no path parsed) — [[8f7aa56f50e0]], [[be52d53be15a]], [[a9745af99fbd]], [[150ebde6f75b]]
- [[9e83db4253bd]]

## Edge Cases

### E2: Added leaf in new module

- **When** `Diff` then `Classify` are called — [[cb262b280963]], [[f1a672216ce9]]
- **Then** gamma's envelope change and gamma's component change carry the levels structural and arch_impl, the component change with Module=`"gamma"` — [[08a0629535ed]], [[c986698804e3]], [[5d10a41acc02]]

### E3: Removed entire module

- **When** `Diff` then `Classify` are called — [[cb262b280963]], [[f1a672216ce9]]
- **Then** every node of beta appears as a change of kind removed — [[cc82a78416e8]]
- **And** the removal of beta's `meta/<BETA_HASH>` envelope leaf carries the level structural — [[08a0629535ed]]
