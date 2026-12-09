# Hasher

Computes cryptographic hashes for merkle tree nodes. Every digest in the tree is
taken here: [[6c556c0db942|one hash per content file and per JSON file in the
spec]] for the leaves, and one hash per interior node above them.
[[26358c05face|The same bytes must always produce the same digest, and the
interior digest must not depend on the order children were discovered]] — that
requirement is what fixes the composition below, not a convenience.

## Responsibilities

- Compute SHA-256 hash of a file's contents (leaf hash)
- Compute SHA-256 hash of a byte string handed over directly (leaf hash for a node that has no content file)
- Compute SHA-256 hash of a sorted list of child hashes (interior hash)
- Compute SHA-256 hash of a leaf's own bytes together with the hashes of the units it carries (composed leaf hash)
- Return hashes as hex-encoded strings

## Interface

Four operations, none of which knows anything about the spec graph.

**Leaf hash from a file** — given a path, the SHA-256 digest of that file's
bytes, rendered as 64 lowercase hex characters. The file is read as bytes: no
line-ending normalisation, no trailing-whitespace trimming, no parsing. A file
that cannot be opened or read is an error naming the path, never a substitute
hash, so the failure reaches the caller instead of silently entering the tree.

**Leaf hash from bytes in hand** — the same 64-hex digest over a byte string
handed over directly, with no path involved and no failure mode. This is what
gives a leaf that has no content file its digest: a requirement's or an api's
JSON fields are serialised and the resulting bytes hashed here.

**Interior hash** — given the content hashes of a node's children, the SHA-256
digest of those hashes sorted and joined:

```
interior_hash(child_hashes):
    sorted = sort_ascending(child_hashes)   # byte order over the hex strings
    return sha256_hex(join(sorted, ""))     # no separator, no length prefix
```

The inputs are the children's hex hash strings, not their keys and not their
file bytes, and they are joined with nothing between them. The sort is what
makes the result independent of discovery order: the same children handed over
in any order produce the same interior hash.

**Composed leaf hash** — given a leaf's own bytes and the leaf hashes of the
units it carries, one digest over both. This is the algorithm
[[6c556c0db942|Compute leaf hashes]] names for units, so it is stated here as
one:

```
composed_leaf_hash(own_bytes, unit_hashes):
    units = sort_ascending(distinct(unit_hashes))
    return sha256_hex(own_bytes + join(units, ""))
```

The caller decides what `own_bytes` and `unit_hashes` are, and the requirement
fixes it: for an ordered owner's content leaf, the file's bytes and the hashes
of the units the leaf lists; for a requirement or an api, its serialised fields
and the hashes of the units it owns; for a module, the bytes of its `module.json`
and the hashes of the units the module owns, which is its meta leaf. A unit is itself a leaf hashed from bytes
in hand — its serialised fields — before anything that carries it, so its hash
is ready when the carrier's is taken. Composition is depth one: a carried
unit's hash is its own, never folded with the units its text links. The unit
hashes are sorted and deduplicated because the order and any repetition are
already in the leaf's bytes; folding them in a second time would add nothing.
With no units carried, the composed hash is the plain leaf hash of the same
bytes, so a spec holding no units file hashes exactly as before.

## Design Rationale

### SHA-256

SHA-256 is used for its collision resistance and stdlib availability (`crypto/sha256`). The hash output is 64 hex characters, compact enough for snapshot files and git diffs.

### Sorted children

Interior node hashes are computed from lexicographically sorted child hashes. This ensures determinism — the hash is independent of the order its children arrive in. Two spec directories with identical content always produce identical trees.

### Hex encoding

Hashes are stored as hex strings, not raw bytes. This makes snapshot files human-readable and diff-friendly in git.

## Call sites

Hasher has no direct CLI surface. It is composed by `TreeBuilder`, and a tree
gets built wherever a command needs the current spec's hashes. That is not
only the snapshot pipeline:

- `spex diff` — builds the current tree to compare against the loaded snapshot.
- `spex ingest` SnapshotSaver — rebuilds the tree from the current spec to
  persist a fresh snapshot alongside the journal appends, on complete
  receipts.
- `spex ingest --mode refresh` — RefreshHandler builds its own tree, both to
  gate the run against the previous snapshot and to read off it the content
  hashes it writes into the journal's change events.
- `spex validate` — the link check builds a tree to collect the leaf keys an
  inline spec link has to resolve against.
- `spex plan` — the spec graph it loads carries a tree built the same way.

There is no standalone `spex hash` command. A separate CLI step that built
and persisted the tree on demand would either write a snapshot matching
current content (stalling the next `spex diff`) or desync the snapshot from
the journal (breaking the snapshot+journal atomicity invariant). Both
fail modes are avoided by keeping snapshot reads inside `spex diff` and
`spex ingest --mode refresh`, and every snapshot write inside `spex ingest`.
