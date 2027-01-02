# Hashing tests

## Setup

- [[94ac712247e2]]
- [[2685227bc734]]
- [[f658e17f669a]]

## Scenarios

### S6: `BuildTree` over the full fixture

- Call `BuildTree(tmpdir)` on the full fixture directory, as an end-to-end verification. — [[3205e9f72e3f]]
- Compare the hash of each leaf node with `HashFile` of its corresponding file. — [[a2bc85f7af8a]], [[da7fb00b47b4]]
- Compare the interior hash of the `alpha` module with `HashChildren` over the hashes of its children. — [[8a2c4f296709]], [[bd6317f39b86]]
- Compare the root hash with `HashChildren` over the hashes of its five children. — [[a2638641a2a7]], [[bd6317f39b86]]

### S8: A fixture with two modules

- For the real-world case of several modules in a project, call `BuildTree(tmpdir)` on a fixture with two modules `alpha` and `beta`, each with distinct content files. — [[a2638641a2a7]]
- Read the children of the root, where `alpha` and `beta` are the modules. — [[a2638641a2a7]]
- Read the subtree of `alpha` and that of `beta`. — [[8a2c4f296709]], [[a2638641a2a7]]
- Edit a leaf under `alpha` and read the module hash of `beta`, which stays unchanged. — [[8a2c4f296709]]
- Check the root hash as in S6, here for the order in which the module hashes are combined at the root level. — [[23e3da030f94]], [[bd6317f39b86]], [[a2638641a2a7]]

### S10: The default profile and a byte-identical declaration

- As the acceptance criterion that no existing hash moves, call `BuildTree` on the fixture directory once under the default profile and once under a `spec/profile.json` byte-identical to the default declaration. — [[83ece0c749e3]]
- Compare every leaf hash and the root across the two trees: they are identical. — [[83ece0c749e3]]
- Build this repository's own spec under the default profile and compare it with the snapshot: every identity hash that the snapshot records is reproduced, and, where the title-to-name adoption rename is refreshed into the snapshot, every leaf hash as well. — [[83ece0c749e3]], [[8b6d50fb07e7]]
- Because the hash inputs, the identity strings and the declaration-derived field sets, are unchanged under the default profile, read a moved hash as the sign of an implementation that derives either of them from the profile incorrectly. — [[83ece0c749e3]], [[8b6d50fb07e7]]

### S11: A profile-declared `endpoint` type with a content file

- Under a profile declaring an `endpoint` type that is content-bearing and module-scoped, call `BuildTree` on a fixture module carrying one endpoint with a content file. — [[f8a485efe68f]], [[391f7374b753]]
- Count the leaves that the module node holds for the endpoint, and compare the key of the leaf with the endpoint's identity hash and its hash with that of the endpoint's content file. — [[f8a485efe68f]], [[8b6d50fb07e7]], [[a70c7a4f8ed8]], [[391f7374b753]]

### S12: An `endpoint` type with a `hashed: false` field

- Declare in a profile an `endpoint` type that is module-scoped and has no content leaf, with a required `protocol` text field and an optional `note` text field declared `hashed: false`. — [[83ece0c749e3]]
- Call `BuildTree` on each of two fixture builds identical except for the `note` value on one endpoint, and compare the endpoint's leaf hash across the two. — [[83ece0c749e3]]
- Edit `protocol` instead of `note` and read the endpoint's leaf hash, which moves. — [[83ece0c749e3]]
- Compare the `meta/<module-hash>` envelope leaf in both cases, with `note` edited and with `protocol` edited: it differs in each. — [[69ab3eb5e3d2]]

### S13: Three units in `alpha/claims.json`

- Extend the fixture at `spec_version` 2 with an `alpha/claims.json` holding three units: one owned by an `alpha` requirement, one owned by Comp1 and listed in `arch_comp1.md` as a unit item, and one owned by the `alpha` module. The text of the Comp1-owned unit links the requirement-owned one. — [[2537ae96ed01]]
- Call `BuildTree`, and call it again after each of three edits made one at a time: the text of the Comp1-owned unit, of the requirement-owned unit and of the module-owned unit. — [[56b6e6ff09ec]], [[4164cf13da80]], [[335abb810364]], [[69ab3eb5e3d2]]
- In the first build, read the `claim` leaves under `alpha` and their keys. — [[8a2c4f296709]], [[8b6d50fb07e7]], [[3341fa9324c7]]
- In the first build, compare the requirement's leaf hash with `composed_leaf_hash` computed for the requirement and its unit. — [[335abb810364]], [[2537ae96ed01]]
- In the first build, compare Comp1's leaf hash with `composed_leaf_hash` computed for `arch_comp1.md` and its units. — [[4164cf13da80]], [[2537ae96ed01]]
- In the first build, compare the hash of `meta/<alpha>` with `composed_leaf_hash` computed for the `alpha` module and the unit it owns. — [[69ab3eb5e3d2]], [[2537ae96ed01]]
- After the edit of the Comp1-owned unit, compare that unit's leaf, Comp1's leaf and every other leaf with the build before the edit. — [[4164cf13da80]], [[e9b694af55fe]]
- After the edit of the requirement-owned unit, compare the leaves of that unit, of the requirement and of Comp1, whose unit links the edited one, with the build before the edit. — [[335abb810364]], [[7b9e8a719f3b]], [[e9b694af55fe]]
- After the edit of the module-owned unit, compare that unit's leaf and `meta/<alpha>` with the build before the edit. — [[69ab3eb5e3d2]], [[e9b694af55fe]]
- After each of the three edits, compare the module hash of `beta` with the build before the edit: it is unchanged in every case. — [[bd6317f39b86]], [[8a2c4f296709]]

### S14: The original fixture with no units file

- Call `BuildTree` on the original fixture, with no units file, under the default profile at profile format version 3. — [[5b4af7255914]]
- Compare every leaf hash and the root with those that a binary that does not support units builds from the same fixture, which they equal, and search the tree for `claim` leaves, none of which exists without a units file. — [[5b4af7255914]], [[8a2c4f296709]], [[3341fa9324c7]]
