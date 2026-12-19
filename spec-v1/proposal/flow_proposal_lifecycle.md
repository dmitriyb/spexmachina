# Proposal lifecycle

## Data Shapes

- [[51ad3b5a14be]]

## Steps

### Data Flow

- [[a9433d269ec9]]
- [[6dea601cc177]]
- [[b1467447cac5]]
- [[ed7802b5a69f]]
- [[e82454b32edf]]
- [[d554c036a806]]
- [[348ddae43b60]]
- [[5d2ec91bc24b]]
- [[739d835ae6bb]]
- [[5fb965c3b030]]
- [[b3094d86d801]]
- [[877d6ee0a1a5]]
- [[23162fdab64d]]

### Key Insight

- [[37169966d06f]]
- [[9a527c813bbf]]
- [[bc4a8ca86853]]

### Traceability Chain

- [[2a78572d15c0]]
- [[a4021bee6285]]
- Registration leaves its two marks. — [[a9433d269ec9]], [[348ddae43b60]]
- [[30e3119d08d9]]
- [[bd29dbe810ec]]
- [[8bbaa6dd95e3]]
- [[380e759cfe3c]]
- [[b68e123e6077]]
- [[af93fb8e83e4]]
- [[a7bcdbd6e8f4]]

### Proposal file on disk (`spec/proposals/YYYY-MM-DD-name.md`)

- [[bec8ab353c57]]
- [[0fa41082e01d]]
- [[19e67ea6d7e5]]

### [[24180f55c0b4]] → [[97f73ced5a02]] coupling

- [[be8aa5ffff89]]
- names the copy and leaves only the copy and the registered event. — [[42ea495f06b4]], [[348ddae43b60]], [[5d2ec91bc24b]]
- reads nothing else [[24180f55c0b4]] wrote; it groups tasks by their label, resolves the file at render time and reads the title from its H1; a stem with no file is still rendered. — [[7dcae67fb3c5]], [[fad9073a496c]], [[f89d4861b14e]], [[696ab3ebfd38]], [[335c21e22fb4]]

### Proposal reference (pipeline-wide contract)

- [[54d272fc903d]]
- Passed to spex plan, which copies it into the changeset — [[80a60296c516]], [[9a527c813bbf]]
- [[bc4a8ca86853]]
- [[fad9073a496c]]

### [[97f73ced5a02]] → stdout

#### ProposalLog (`--json`)

- proposals: one entry per stem, in ascending stem order — [[fad9073a496c]], [[5becfa633b17]]
- filename: the file's name — [[29a9c19165c9]]
- title: the file's H1 — [[696ab3ebfd38]]
- date: the filename's date — [[74c77ee8cf7f]]
- tasks: in input order — [[34fc54143d66]]
- id: the task id — [[96479773773e]]
- status: the reported status — [[1af95613fbba]]
- action: created or closed — [[b8e34ce2ecb3]]
- summary: the task's title — [[babac4a7079a]]
- [[3eccc77aa7a9]]
- [[43af06c0ae20]]
- [[ac96014fe15c]]
