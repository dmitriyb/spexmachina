# Lifecycle command tests

## Setup

- [[4a2ef4d19036]]
- [[c9b9115c934d]]
- [[cfd67530228b]]

## Scenarios

- Run [[063aeb01cdfe]] in a directory that already contains a populated `spec/` tree, and compare the written snapshot against the merkle module's encoding of the canonical empty tree, not against a snapshot of the present spec; this is the check that can actually fail in the dangerous direction. — [[b898889f4539]], [[58259ae5568b]]
- After [[063aeb01cdfe]], look for the file of the [[c2674677ac57]] and count its lines. — [[b898889f4539]]
- Run [[063aeb01cdfe]] where `.spex/` exists, read the exit status, and compare every byte under `.spex/` with its state before the run. — [[bf590c3f4fa1]]
- For the round-trip that spans both commands, run [[c318df455dcc]] after [[063aeb01cdfe]], on the healthy project, and read what it reports for every artifact and the exit status. — [[d9fa52e8cbb8]], [[0158a3665a37]]
- Run [[c318df455dcc]] on the damaged fixtures, and read its report on each missing or unreadable artifact and the command named there, the one for a damaged file inside `.spex/` included. — [[d9fa52e8cbb8]], [[ce72b178c75f]], [[4355d2c4863d]]
- Run [[c318df455dcc]] against every damaged fixture, and compare the directory byte for byte with its state before the run. — [[33fe24594d9f]], [[9ec22459bad0]]

## Edge Cases

- Run [[c318df455dcc]] in an uninitialised directory, where `.spex/` is missing, and read the report, the command it names and the exit code. — [[17575cece883]], [[14353d49d873]]
- Run [[063aeb01cdfe]] in a directory with no `.spex/`, and compare everything outside `.spex/` with its state before the run. — [[b898889f4539]]
