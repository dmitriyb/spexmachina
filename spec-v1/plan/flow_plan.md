# Plan flow

## Data Shapes

- [[261167a031ce]]
- [[54947aa68a84]]
- [[1e816169f43f]]
- [[d09bb6edfe32]]

## Steps

### Position in the pipeline

- Position: third of five, piped after spex diff, reading the diff it writes, in one invocation. — [[9fafa31e161d]], [[e41d17035896]], [[2c1c189a7588]], [[384a0e19e8be]]
- Hand-offs: through files; validate a gate, diff reading the spec directory. — [[9643d0314836]], [[96c46d51a805]]
- The adapter: twice, its export half before plan and its apply half after, the apply half writing the receipts; the tracker read once a cycle. — [[eb750246630e]], [[8bb0ec98c112]], [[6875340213cc]], [[9851b20a17e7]], [[164b57e6509b]]
- Surfaces: four of the five stages; the dashed "spec change" node is the spec change. — [[98532b91cdca]], [[fc3b11802bda]]
- The changeset: reviewed in a git diff, written to stdout or `--out`. — [[a19ef3f83f38]], [[7d28790eb3ec]]
- A partial run: the snapshot unwritten, tracked work resurfacing, only the unlanded ops next. — [[ab08981298da]], [[027420ac3742]], [[996f23ca1a92]]

### Plan internals

- [[319182d89736]]
- [[fab3abe1b119]]
- **Load the inputs.** plan command: the diff, refused with errors before the fold; the [[c2674677ac57]] and the run's registration; the spec graph; the git head. Absorption: entries validated, a mark off a modified node refused, an invalid entry refused, marked changes withheld, never classified, absorbed entries composed. The profile: the plan-relevant list, its default, one list for the gate and the layers. — [[2c1c189a7588]], [[17639ba08417]], [[02c4afca7c32]], [[db746504753f]], [[823106abd931]], [[b8e4485b035a]], [[0ee6a1a14192]], [[995edb29d230]], [[3739e631e841]], [[3a61720f57a1]], [[c6701b4ddc25]], [[662e606ba09b]], [[eb406756cf44]], [[50a6d061241d]], [[48567ebfba41]]
- **Join the tracker's view.** task reader: the one reader of task state, validating on read, one entry per task, the tracker's whole contribution, no tracker command; status joined by task id, no status for an unlisted task, read as finished; nothing written back. — [[fbdc5abacd0a]], [[44b14bdb6e0b]], [[b47d0a6a539f]], [[d00e497b1719]], [[c0db8b8745d9]], [[b9ad0aa57652]], [[fe1fc0b778c9]], [[c4184919f2c1]], [[b8bbe2d981a5]]
- **Match.** node matcher: identity-hash lookup, three lists. — [[67f4bcd31544]], [[f205c3c9c19a]]
- **Classify.** action classifier: from the three lists, create, close or retarget, two decisions on one input, deps from the spec graph, names from the spec graph; a claimed task's changed node and removed node refused. — [[3dee36153a6c]], [[e2c0d4c23104]], [[60ff46cefeff]], [[49d7f7fe500a]], [[92e8c901f25b]], [[29ac67a0d123]], [[042794c20ad6]], [[5c5ffdbd5a18]]
- **Order.** topological sorter: the layers, Kahn's algorithm within each, the tiebreak, an unplaced kind refused, a later-layer dep refused; op ids from canonical keys, stable under reordering. — [[431df0828490]], [[89c1b340f844]], [[ff800b84f4c9]], [[01a56ae34889]], [[f67213ba74ee]], [[7e8415932471]], [[9125121885b6]]
- **Label.** idempotency labeler: one label a request, the referent event's eid, node-bearing creates, cleanups, cleanups minting their removal, the epic, from the registration; a retarget's label, in its labels array. — [[d0a5a633331b]], [[0e38ddc26373]], [[7cb6babb37c0]], [[a35a4ba6f3fe]], [[4b99d2ee5948]], [[2202f77f9d64]], [[d2b62b5efd3e]], [[309b991dce89]], [[5c1474d430e2]]
- **Resolve the references.** RefResolver: each dep classified, two ref shapes, finished deps dropped, an untracked dep refused, every parent the epic, priority decided by the priority walk. — [[b79bf9d58e34]], [[861100c4e231]], [[96f049f7bd95]], [[42ae5ab1bf28]], [[b70aed82892e]], [[cbf485ca2010]], [[2bd276dbc1a5]]
- **Compose and write.** changeset builder: layer edges, cleanups on retarget targets, retarget ops, close ops, the absorbed array, version 4, canonical field order; plan command: the sink, atomic on `--out`. — [[fdf761c0c788]], [[511717c6db6c]], [[35810a3e3580]], [[84784c8b4998]], [[6be251807cbc]], [[d74c862ebaff]], [[bf4fcae2e7a6]], [[7d28790eb3ec]], [[c3505d7908b7]]
- [[1d9bfb523ae8]]
- [[32659449120a]]
- [[96c20fe04abb]]

### merkle diff (input)

- [[51380a7e7f1c]]
- [[f9c0b4134aed]]
- [[b672b28dc348]]
- [[98b98cc5df4f]]
- [[de548b65f0bc]]
- [[4a84b5c03e09]]

### `tasks.json` (input)

- [[f5ca965fbfa4]]
- [[4287086d5075]]
- [[61e384e333fd]]
- [[758e8e872eb3]]
- [[aa6ca52cba2d]]
- [[660317ca0c20]]
- [[e59572c68b9f]]

### [[80afb22dab75]] → [[972faea162a6]]

- [[c566c4e0a930]]
- [[5248f060e157]]
- [[ed272409de06]]
- [[545fe178edfa]]
- [[483788f46104]]

### [[972faea162a6]] → [[8aa1ab5ac102]]

- **matched**: every pairing storing the hash — [[2f46759eba0e]], [[67f4bcd31544]]
- **unmatched**: a change no pairing refers to — [[643a5b1aff41]]
- **orphaned**: a pairing whose node was removed, with its node type — [[166641ef37fd]], [[2c2276508337]]

#### The gate, by node type

- module: admitted, never carried, a dead row — [[44d9cffee289]], [[8562aa48d92c]], [[915e37d47a30]]
- component: admitted, a feature task — [[4fb3812bdd6d]]
- data_flow: admitted, a dedicated task — [[de548b65f0bc]]
- api: dropped, its components carry the work, a surface — [[4a84b5c03e09]], [[4c57859c3c72]], [[916152828669]]
- test_section describing two or more components: admitted, its own task — [[ea5c61d5c384]], [[de68913dd9c1]]
- test_section describing one component: folded into that component's task — [[b79b7ee90153]]
- test_section whose coupling cannot be established: admitted — [[06a1367090e9]]
- meta, requirement: skipped upstream — [[f9c0b4134aed]]

### [[8aa1ab5ac102]] → the builder chain

- [[55584a4ca6e7]]
- [[503f9dd2cc6a]]
- [[a9117872d13b]]
- [[9e695cdbc864]]
- [[2b73fa27a4d8]]
- [[62163ec00f80]]
- [[2766cf5a80ae]]
- [[3c22102087e1]]

### [[c2674677ac57]] reads (input)

- the fold's pairing: the matching key, its other uses; tombstones in neither projection, a re-added node new work, no finished parent; — [[67f4bcd31544]], [[68478cca8b68]], [[fb842267a1fe]], [[74d7adbd6577]], [[6ddcd3b2ead2]]
- the node's latest change event: a cleanup's referent, an earlier removal's eid, the whole lineage; — [[3473fe5e1c72]], [[bfaa52f06d89]], [[32a5eddf3c82]]
- the run's registration: from the parsed events, apart from the fold, the fold's epic pairing, a missing registration an error. — [[db746504753f]], [[caf4eb7fb3cd]], [[4ff5b9666326]], [[191964a8e3f8]]
- [[7325754c4541]]

### `changeset.json` (output)

- [[00694134c236]]
- [[eeeb10b91184]]
- [[e1ee34a827a1]]
- [[25bab7ffda4f]]

### Error Paths

- exit. — [[17639ba08417]], [[805988b14892]]
- exit. — [[319182d89736]], [[871ca3d870f1]], [[66eb42802d00]], [[dc1e98297f44]]
- every such task named, exit. — [[29ac67a0d123]], [[042794c20ad6]], [[c5665195194d]], [[5c5ffdbd5a18]]
- the node named, exit. — [[995edb29d230]], [[3739e631e841]], [[833b65733008]]
- exit. — [[a3887928e12b]], [[eab5b8cfea0f]]
- exit; a matched modified node whose task finished among them. — [[01a56ae34889]], [[33200ffc645a]], [[8eb6a957815c]]
- exit. — [[f67213ba74ee]], [[eab5b8cfea0f]]
- no create for any kind, the run proceeding, exit. — [[e33a75c8fac2]], [[59b2e08c5056]], [[c5e4af44a494]]
- named, exit. — [[42ae5ab1bf28]], [[2361be2aa3b5]], [[eab5b8cfea0f]]
- priority 3, silently. — [[54a1d8256f8d]], [[4ed3f64d9f37]], [[7e5761122566]]
- exit. — [[4867eedc7870]], [[66eb42802d00]]
