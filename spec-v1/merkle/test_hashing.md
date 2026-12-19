# Hashing tests

## Setup

- [[60ecbd4b05de]]
- [[d7baf7a0466b]]
- [[b1fb7ba8ae6d]]
- [[6ddb4f6f012b]]
- [[6d0959693904]]
- [[83d2c8fbfa4d]]
- [[5a4b7a68d330]]
- [[511a22191bdb]]
- [[d49d161f9d12]]

## Scenarios

### S6: `BuildTree` over the full fixture

- [[a258dba30bcf]]
- **When** `BuildTree(tmpdir)` is called — [[dfe1467b7a4b]]
- **Then** each content leaf's hash matches `HashFile` of its content file (content leaves), each requirement leaf's hash is that of its serialized fields (requirement leaves), and the `meta/project` leaf's hash is `HashFile` of `project.json` (project envelope) — [[076e8fea6c98]], [[ea2932bf1ea0]], [[a73eb1c36b9b]], [[7f327e2bea4e]]
- **And** the `alpha` module interior hash equals `HashChildren` over the meta envelope leaf hash plus each spec-node leaf hash directly (module children, interior hash) — [[5460b4f6c1ae]], [[b9307f38a3a6]]
- **And** the root hash equals `HashChildren` over its five children's hashes — the project envelope leaf, the two project requirement leaves, and the `alpha` and `beta` module hashes (root children) — [[b9307f38a3a6]], [[af38ae01cab6]]

### S8: A fixture with two modules

- **When** `BuildTree(tmpdir)` is called — [[dfe1467b7a4b]]
- **Then** the root has children: `meta/project`, one leaf per project requirement, `alpha` and `beta` (root children) — [[af38ae01cab6]]
- **And** editing a leaf under `alpha` leaves `beta`'s module hash unchanged (interior hash) — [[b9307f38a3a6]]
- **And** the root hash equals `HashChildren` over all of those child hashes — [[b9307f38a3a6]], [[af38ae01cab6]]

### S10: The default profile against a byte-identical declaration

- **When** `BuildTree` is called on each — [[dfe1467b7a4b]]
- **Then** every leaf hash and the root are identical across the two trees (declared fields, default declarations) — [[b9f843f594f7]], [[80b9474e79d8]]
- **And** building this repository's own spec under the default profile reproduces every identity hash the snapshot records, and — once the title-to-name adoption rename is refreshed into the snapshot — every leaf hash as well (no hash moves) — [[40cd2ec4a11a]]

### S11: A profile-declared `endpoint` type with a content file

- **When** `BuildTree` is called — [[dfe1467b7a4b]]
- **Then** the module node holds one leaf for the endpoint, keyed by its identity hash (identity keys, key independent of the profile) and hashed from its content file (content leaves) — [[80bdb8e66264]], [[93a8245cc0fd]], [[076e8fea6c98]]
- **And** the tree's shape is that of every other build (fixed shape, the profile decides the leaves) — [[6bdbec2dcb9b]], [[4017cbb82903]]

### S12: An `endpoint` type with a `hashed: false` field

- **When** `BuildTree` is called on each — [[dfe1467b7a4b]]
- **Then** the endpoint's leaf hash is identical across the two builds (unhashed field, no compiled-in exclusion), while editing `protocol` instead moves it (declared fields) — [[796d812ec21f]], [[e13a96f931d4]], [[b9f843f594f7]]
- **And** the `meta/<module-hash>` envelope leaf differs in both cases (meta leaf) — [[449dc1d48d25]]

### S13: Three units in `alpha/claims.json`

- **When** `BuildTree` is called, and called again after each of three edits made one at a time: the Comp1-owned unit's text, the requirement-owned unit's text, the module-owned unit's text — [[dfe1467b7a4b]], [[182c24844595]]
- **Then** the first build holds one `claim` leaf per unit under `alpha`, keyed by its identity hash (unit leaves, identity keys), and the requirement's, Comp1's and `meta/<alpha>`'s leaf hashes are composed with their units' hashes (requirement leaves, content leaves, meta leaf) — [[84985034bebe]], [[80bdb8e66264]], [[ea2932bf1ea0]], [[076e8fea6c98]], [[449dc1d48d25]]
- **And** editing the Comp1-owned unit moves that unit's leaf and Comp1's, and no other leaf; editing the requirement-owned unit moves that unit and the requirement, and not Comp1, although the Comp1-owned unit links it; editing the module-owned unit moves that unit and `meta/<alpha>`; `beta`'s module hash is unchanged in every case (reach of a unit edit, depth one, meta leaf unmoved, completeness unchanged) — [[ea2932bf1ea0]], [[449dc1d48d25]], [[182c24844595]], [[5e09f73e072d]], [[0a8bac47bc2f]]

### S14: The original fixture with no units file

- **When** `BuildTree` is called — [[dfe1467b7a4b]]
- **Then** every leaf hash and the root equal those of the same fixture built by the binary before units existed, and no `claim` leaf exists (carrier without units) — [[caa7d9b96bd3]], [[60615a502dc6]]
