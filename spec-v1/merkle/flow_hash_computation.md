# Hash computation flow

## Data Shapes

- [[a33d79b119a6]]

## Steps

- [[aa9f91ced4e6]]
- [[ba9d3541c797]]
- [[04edea14fb5f]]

### Data Flow

- [[ef6f03e13dc9]]
- [[86e1c3cd4dbf]]
- [[40225e20d0b1]]
- [[91835ec450cd]]
- [[7f05ed950262]]
- [[88c95a1440cf]]
- [[32bbee7c1af8]]
- [[292949e5bdb9]]
- [[827b8fe4c69a]]
- [[0edc1d4f24c9]]
- [[d9b943bc7efc]]
- [[20258e4ce41d]]
- [[a09c4f50319c]]

### Bootstrap (project being born)

- [[baf80293c3a1]]
- [[b5a2e45fa6cf]]
- [[258acf0a4fe4]]
- [[0edc1d4f24c9]]
- [[baf80293c3a1]]
- [[4d710e7368c9]]
- [[bd6d65d052b8]]
- ingest writes the first real snapshot, together with the first events — [[04edea14fb5f]], [[20258e4ce41d]], [[dfa58d950da8]], [[c92e83830270]]
- [[01dd945a7ab9]]
- [[dd7c3104f092]]
- [[a8e1afe8893d]]

### Steady-state (snapshot exists)

- [[409ffe88cee5]]
- [[f94104e57cd9]]
- diff compares the trees — [[0edc1d4f24c9]], [[3cd28c146563]]
- [[795e018079ca]]
- ingest saves on complete receipts — [[04edea14fb5f]], [[24da6737def9]]

### Input

- `spec/project.json` — [[86e1c3cd4dbf]]
- `spec/<module>/module.json` — [[40225e20d0b1]]
- [[6ead85f8fca4]]
- [[867790c7e2ed]]

### Output

- [[194b88c6b22c]]
- [[caf6156d8faa]]
- [[6e2490f5f53a]]
- [[4cf5d791643c]]
- [[215b877b9aec]]

### [[325f48728e04]] → [[dfe1467b7a4b]]

- file_hash: the digest of a content file's bytes, 64 lowercase hex characters — [[076e8fea6c98]], [[988c2208ae02]]

### [[dfe1467b7a4b]] → [[b2fcd9457a28]]

#### Node

- key: the identity hash, 12 lowercase hex characters, or a meta key, meta/project for the project file — [[80bdb8e66264]], [[b2910cbdd964]], [[20eed80b1109]], [[a73eb1c36b9b]]
- hash: 64 lowercase hex characters — [[988c2208ae02]]
- type: leaf, module or project — [[fd84ee9ec484]]
- node_type: a declared type name or meta, absent on interior nodes, the default profile's types, loaded as written — [[9f996cc5c756]], [[22588d49fa5e]], [[965264f3b651]], [[38a2ae227ff3]]
- module: the owning module's identity hash, empty at project level — [[28f4672fc4d2]], [[3733d6496f2a]]
- children: carried by interior nodes, sorted by key for the hash — [[38b970640ff8]], [[b9307f38a3a6]]

### Tree root

- [[af38ae01cab6]]
- [[84985034bebe]]
- [[ea2932bf1ea0]]
- [[899d8e5d024c]]
- [[449dc1d48d25]]
- [[7f327e2bea4e]]
- [[5e09f73e072d]]
- [[202c049c5da9]]

### Absent snapshot

- [[5896dafb62d6]]
- [[0e26137f1adc]]
