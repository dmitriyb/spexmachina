# Self-Update Tests

## Setup

- [[1ecd5607c732]]
- [[3d891bc29f53]]
- [[d8d010a1927e]]
- [[71b58823ad3d]]
- [[ca55ed6a6841]]
- [[77b39cad53bb]]

## Scenarios

- Run the golden upgrade through all its stages, that is, resolve the latest release, download, verify and replace; then look next to the target for the previous binary and compare the version that the target reports with the new one. — [[192dd4f799b5]], [[264d9dee9745]], [[68dac51b5f0b]], [[3aaecc46aec9]]
- Run the install script with the rollback flag, compare the target with the former backup and observe the exit of the script. — [[922ebedc2e71]]
- Serve a tampered archive, that is, one whose signature does not verify; read the exit status, compare the target and the backup with their prior bytes and search the target directory for staged residue. — [[43796df17058]]
- Do a dry-run and an already-up-to-date run, and compare the disk before and after each. — [[938bb0127e9f]]
- Serve a latest release older than the installed version and run the latest path; then give a force flag, read the answer and compare the disk before and after. — [[781d800710a2]]
- Pin an older version explicitly, then read the printed output and the version of the installed binary. — [[c3376194478c]]
- Run the latest path with a `dev` or unstamped current version, then read the output and look for the signature verification of the artifact. — [[571134f55803]], [[99e0026818a2]]
- Make the target directory unwritable and run upgrade mode, then read the message and look for an invocation of `sudo`. — [[a1d14175010a]], [[d5be3c71d102]]
- Introduce a one-byte divergence between the embedded install script and the released copy at the repository root, and run the build. — [[e0c9269a986f]], [[ddb44828a748]]
