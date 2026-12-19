# Lifecycle command tests

## Setup

- [[ea25cba7f4c7]]
- [[72efa734dab3]]
- [[447ec9f799a3]]

## Scenarios

- run [[063aeb01cdfe]] in a directory that already contains a populated `spec/` tree, and compare the written merkle[Snapshot] against merkle's encoding of the merkle[empty tree], not against a hash tree of the present spec. — [[141f44277a98]], [[86a4b701cb80]], [[f9c8d12d18d3]]
- after [[063aeb01cdfe]], check that the [[c2674677ac57]]'s file exists and contains zero lines. — [[277ad20deea3]]
- run [[063aeb01cdfe]] where `.spex/` exists; expect a non-zero exit and every byte under `.spex/` unchanged. — [[95c7f498804b]]
- after [[063aeb01cdfe]], run [[c318df455dcc]]; expect every artifact reported present and readable, and exit 0. — [[f7b75d7efcd3]], [[f978e6997624]]
- run [[c318df455dcc]] on each damaged fixture and on the fresh empty directory; expect each missing or unreadable artifact listed with a fixing command, [[063aeb01cdfe]] named for the missing `.spex/` and not for a damaged file inside it. — [[aaf3a446c611]], [[839487d89faa]], [[c13814516016]], [[664d9f3503de]], [[a9d85b8e8347]], [[ea25cba7f4c7]], [[58696e01581a]], [[d23d02d16ad6]]
- run [[c318df455dcc]] against every damaged fixture, with no flag and with each flag and mode it accepts; compare the directory byte for byte with its state before the run. — [[4c28133eb9c2]], [[81cb92e4bb0c]], [[1bb81ccded7f]]

## Edge Cases

- run [[c318df455dcc]] in the fresh empty directory; expect the project reported as never initialised, [[063aeb01cdfe]] named, and the [[836438792f06]] exit rather than a crash on absent files. — [[1b66ca5b854a]], [[58696e01581a]], [[86429a4e2a40]]
- run [[063aeb01cdfe]] in a directory carrying state files at the retired pre-lifecycle in-spec locations but no `.spex/`; expect it to proceed as in the fresh empty directory, write nothing outside `.spex/`, and leave those files byte-identical. — [[6b7d95bf62d7]], [[6e0630153db0]]
