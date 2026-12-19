# Diff and classification flow

## Data Shapes

- [[b83299831ce9]]

## Steps

### Data Flow

- [[0edc1d4f24c9]]
- [[32bbee7c1af8]]
- [[3cd28c146563]]
- [[2b9e635b9401]]
- [[e9bb035b5677]]
- [[8fc031d10092]]
- [[150ebde6f75b]]
- [[8f7aa56f50e0]]
- [[5d10a41acc02]]
- [[6b5ac61105f0]]

### Input

- [[0edc1d4f24c9]]
- The stored snapshot, at its resolved location — [[111c435c55a7]], [[292949e5bdb9]]
- The resolved profile, handed in by the diff command as the classifier's third input — [[f14aafd51fa2]], [[60e3f0065b32]], [[d2a6416345e0]]

### Output

- [[f1c507955a51]]
- [[e9c612f809f3]]
- [[20eed80b1109]]
- [[e6c6fd7305dd]]
- [[63f57e2c62c1]]
- [[2abd12986fa1]]
- [[5d10a41acc02]]
- [[a9745af99fbd]]
- [[3d1eea5bc88e]]
- [[2d945ea94850]]
- [[9c691f740ea4]]
- [[dfc5cde2b5e6]]

### [[b2fcd9457a28]] → [[cb262b280963]]

#### snapshot

- nodes: every node in a flat map, keyed by node key, identity hash, not file path — [[5009d34312d6]], [[3732fc52fb35]], [[80bdb8e66264]]
- root_hash: 64 lowercase hex characters — [[988c2208ae02]]
- [[eba8bec4f1e0]]
- [[cd929e7ced91]]
- [[cc82a78416e8]]
- [[a55790ec5983]]

### [[cb262b280963]] → [[f1a672216ce9]]

#### change

- key: the identity hash or a meta key — [[80bdb8e66264]], [[20eed80b1109]]
- node_type: a declared type name or meta; the default profile's types; a removed leaf's type as the snapshot recorded it — [[9f996cc5c756]], [[965264f3b651]], [[38a2ae227ff3]]
- the owning module's identity hash, empty at project level — [[28f4672fc4d2]], [[a9745af99fbd]], [[3733d6496f2a]]
- change_type: added, removed or modified — [[e6c6fd7305dd]]
- old_hash: empty on an addition — [[3d1eea5bc88e]]
- new_hash: empty on a removal — [[2d945ea94850]]
- [[bc977a4a18b5]]

### [[f1a672216ce9]] → downstream

- classified change: the change plus — [[8f7aa56f50e0]]
- impact_level: one of four levels, or unknown — [[af90e8718730]], [[63f57e2c62c1]], [[2abd12986fa1]]
- module: the module's name, empty at project level, the hash when no name is known — [[5d10a41acc02]], [[3733d6496f2a]], [[1d04ad7d6a50]]
- [[be52d53be15a]]
- [[058878c0beb8]]
- [[215b877b9aec]]
- [[c986698804e3]]
- [[4117b51352cf]]
- [[a8fcab260d2c]]
- [[08a0629535ed]]
- [[6e2490f5f53a]]
- [[41f62c2c59e2]]
- [[bbc4814cc001]]
