# Registration tests

## Setup

- [[b4826d4470a1]]
- [[75bbbc46e608]]
- [[aa4acfdc55b5]]
- [[38febebedd76]]
- [[b98a78be1576]]
- [[383d38f010ce]]

## Scenarios

### S1: Register a valid project proposal

- To register a valid project proposal, take `valid-project.md`. — [[c832987e67a1]], [[aa4acfdc55b5]]
- Call `Register("input/valid-project.md", "spec")`. — [[a542a59b150e]]
- Look for the copy in `spec/proposals/`, and compare its name with the current date and the proposal's H1 heading. — [[a542a59b150e]], [[090344883a88]], [[572251a63670]]
- Compare the bytes of the copy with those of the source. — [[8a494fbbc87b]]
- No test asserts the 0644 file permissions on the copy. — [[0b60b244633f]]
- Count the lines added to the [[c2674677ac57]], and compare the `eid`, `proposal` and `git_head` of the event with its stated form, filled in with the head `cafe1234` and the `<slug>`. — [[45bb7c0a778f]], [[654158a7dcaf]], [[b6d4c0633ee7]]
- Read the error value that the function returns. — [[3c5654691af6]]

### S3: Project proposal with missing sections

- Take `partial-project.md`, which contains `## Vision`, `## Modules` and `## Key requirements`. — [[c832987e67a1]], [[aa4acfdc55b5]]
- Call `Register("input/partial-project.md", "spec")`. — [[a542a59b150e]]
- Read the message of the error that the function returns, and search it for "Design decisions". — [[3f20afd80f38]], [[df8c8ec7e30e]]
- List `spec/proposals/` and read the lines of the [[c2674677ac57]]. — [[657c0bb03139]]

## Edge Cases

### E3b: Crash recovery

- For crash recovery with the event appended and the file not copied, take a [[c2674677ac57]] that already holds the `registered` event a prior interrupted run appended, with `eid: "cafe1234:<slug>"`, and no file in `spec/proposals/`. — [[5956d5c6eb9a]]
- Call `Register` for the same proposal with the same git head as the interrupted run. — [[5956d5c6eb9a]]
- Count the `registered` lines for the slug in the [[c2674677ac57]]. — [[5ecd09126a7f]]
- List `spec/proposals/` and read the error value that the function returns. — [[5956d5c6eb9a]], [[3c5654691af6]]
