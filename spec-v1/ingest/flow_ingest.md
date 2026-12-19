# Ingest flow

## Data Shapes

- [[72b4039a9fda]]
- [[e1c78fd5040a]]
- [[54a809acd0a9]]
- [[aff0ca5412fa]]
- [[6c5a30bfeb87]]

## Steps

- [[cdf439788c89]]
- [[3201310da390]]
- [[ae675040e4f4]]
- [[a02cfd2f8942]]
- [[37eff3d5f6d7]]
- [[063cd0660fd0]]

### Mode: normal (default)

- **Pre-flight.** Both files are loaded and parsed, and only then their versions are checked and every receipt and every op matched to its counterpart. — [[87fb9fc05da3]], [[cdf439788c89]], [[5359e27e7f64]], [[60b66f771e54]], [[644c1d418de3]], [[3753f2d25b28]]
- **Reconcile.** [[2b5158af774b]] constructs the batch through event builder in memory, over one per-run state whose eid predicate drops what is already present, with op-born eids. Absorbed entries join the same batch, one event each with absorb-born eids, closed by one refresh receipt, on partial runs too. invariant checker then checks the batch, and [[c2674677ac57]] encoder validates each surviving line it encodes before the atomic write. — [[5705df1f2ce4]], [[50588cb568e7]], [[a1a74896d8cb]], [[68503693049a]], [[6627e3c975c0]], [[1946f405e5be]], [[df18be29814f]], [[a0ab097ba606]], [[ff762c98c906]], [[ec05b23701ab]], [[830223908dde]], [[e518aeb9ecf1]], [[862ebe7af350]], [[063468a9d541]], [[c49a48f26ab0]], [[f6224728d653]], [[820e9b5ed38c]]
- **Save the snapshot.** snapshot saver is handed the receipts' status and writes only on complete, from the current merkle tree, atomically. — [[a8f181463942]], [[ae675040e4f4]], [[e0b32acdfd41]], [[820e9b5ed38c]]
- **Report.** One summary on stdout. — [[226682ee8b74]]

### Mode: refresh

- [[c49694af1a45]]
- [[d24cb60f0334]]
- [[5f07bcccb5aa]]
- [[da433bc854cc]]
- **Pre-flight.** Both inputs must be empty and the [[c2674677ac57]] non-empty, a completed cycle being required; the guard keys on the [[c2674677ac57]]. — [[ec2b7739f7de]], [[9a1a5778fcd1]], [[40bc9841a05c]], [[7cf778efd23d]]
- **Compute the diff.** The merkle tree is rebuilt and diffed against the pre-refresh snapshot. — [[a015715185b1]], [[147c94ed22af]]
- **Refusal gates.** Checked before anything is constructed: a non-absorbable added or removed entry and an added or removed meta or module leaf refuse the run, writing nothing and reporting a structured error; pairings are not gated. — [[938ac5721b3d]], [[5f07bcccb5aa]], [[1a50aefff6c9]], [[febe455ff339]], [[6a8676257e8a]], [[bbe3f5ddfabb]]
- **Construct the absorption.** Content drift and structural entries each get their own event, hashes off the trees, closed by one refresh receipt stamped with the given commit. — [[92be788169fe]], [[7c72e4734708]], [[ff762c98c906]], [[49d74e7ca43b]], [[830223908dde]], [[e4313fa9ec14]]
- **Commit.** The append and the snapshot write commit together, through the same atomic writer. — [[3201310da390]], [[37eff3d5f6d7]]
- **Report.** One summary on stdout. — [[226682ee8b74]]

### Summary output (mode: refresh)

- [[c818efc2d6f2]]
- [[e061ad32d440]]
- [[d1fbdfde1b11]]

### Per-Op Construction (mode: normal)

- ok create: node-bearing, modified over a prior after hash, cleanup (journaled removal or minted removal), epic; every ok create paired, every receipt referencing an event, no close for a finished predecessor and lineage kept. — [[7b48e297f935]], [[f327151fa676]], [[16590fea3307]], [[5cdf10559ce8]], [[92bd94665416]], [[d30a5075e663]], [[4ee057c5bdbd]], [[7d03461a12df]], [[f204eb8b8374]], [[3a60af2f0f58]]
- ok create with was_existing true: present lines dropped, only the missing pairing appended. — [[1946f405e5be]], [[0a32a262f4ce]]
- ok removal close: removed event plus task_closed. — [[7dd8bd2f4716]], [[57d817dc2694]]
- ok fold-back close: a coupled test_section edit, modified event plus task_closed, no task_created. — [[3629ce3704ba]], [[74dc0a13f677]], [[5d37246db8a9]]
- ok retarget: modified event plus task_retargeted. — [[00a8aedee016]]
- no receipt, modified event, absorb-born eid, one refresh receipt. — [[ff762c98c906]], [[f4a20f0e9984]], [[a0ab097ba606]], [[ec05b23701ab]], [[830223908dde]]
- error or skipped: nothing. — [[f68edb74575f]]

### Per-Entry Construction (mode: refresh)

- drifted content leaf: one modified event. — [[92be788169fe]]
- absorbable structural entry: one added or removed event. — [[7c72e4734708]]
- everything absorbed: one closing refresh receipt. — [[830223908dde]]
- no drift: nothing constructed, neither file written. — [[c086d6253f4c]], [[67634952ab27]]

### Error Paths

#### Both modes

- [[b001b83365e8]]
- [[049dcc271f89]]

#### Mode: normal

- Extra or missing op ids. — [[644c1d418de3]], [[3753f2d25b28]]
- nothing written. — [[6e378f291594]], [[6a8676257e8a]]
- Snapshot write failure: the snapshot keeps its content, and the re-run appends nothing. — [[820e9b5ed38c]], [[59ce64658966]]

#### Mode: refresh

- [[a956704f63a5]]
- [[ec2b7739f7de]]
- structured error, files unchanged. — [[5f07bcccb5aa]], [[1a50aefff6c9]], [[6a8676257e8a]]
- both files rolled back. — [[e47ab6959cfc]], [[3201310da390]]

### Success Paths

#### Mode: normal

- Complete run: ok ops appended, snapshot rewritten. — [[f68edb74575f]], [[ae675040e4f4]]
- Partial run: exit 0, only ok ops' lines and absorbed entries appended, snapshot unchanged. — [[6de4b1f081f7]], [[f68edb74575f]], [[e518aeb9ecf1]], [[a02cfd2f8942]], [[ae675040e4f4]], [[5c88d83c1157]]
- Re-run against the same inputs: exit 0, nothing appended. — [[17f6e1d707cc]], [[59ce64658966]]

#### Mode: refresh

- Drift present: exit 0, events plus receipt appended, snapshot rewritten. — [[9b00a84f8aca]], [[830223908dde]], [[e1aa7e97911a]]
- No drift: exit 0, neither file written, git status clean. — [[9b00a84f8aca]], [[67634952ab27]], [[111a3d9a867b]]
- Re-run after a successful refresh: both files unchanged. — [[111a3d9a867b]]
