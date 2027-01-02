# Release Pipeline Tests

## Setup

- [[8e29582a70e7]]
- [[88b388dc7c21]]
- [[1a9494a2995c]]

## Scenarios

### Artifacts

- Push the tag, count the releases that it triggers, and list the archives of the release with their names. — [[ccb82121d430]], [[e699eb2f1029]], [[948dd4d85782]]
- Run [[283080bfd0cd]] with the binary of each archive and compare the output with the version of the tag, the release commit and the build date. — [[90b555fe14f6]]
- Build the same tag twice and compare the binaries byte for byte. — [[f65933ad46a3]], [[dcc2c9f00696]]
- Verify each archive against the release-signing public key with the SSHSIG file-namespace check, then flip a byte in the archive and run the same check again, which now fails. — [[14e9a8e500d5]]
- Recompute the sha256 sums of the archives independently and compare them with the consolidated checksum file, then look for the per-artifact checksum file of each archive. — [[e797c5ca9973]]
- Verify the SLSA build-provenance attestation of each archive against the repository and the commit of the tag. — [[5b3c54140e96]]

### Manifest

- Take the manifest from the release and compare its entries with the list of the four published archives, looking also for the intermediate per-target directories of `goreleaser` and for the metadata file. — [[d5e1f2a70d08]], [[dafc6fee34c7]]
- Recompute the sha256 and the size of each archive from the downloaded bytes and compare them with the values of its manifest entry, also where the bookkeeping of `goreleaser` agrees with the manifest. — [[995ceb7c8c83]], [[82e897c52801]]
- Read from the manifest the tool, the tag-derived version, the commit, the build date and the schema version. — [[8fbdb09e828b]], [[25ee1d1ef02b]]
- Resolve a single target, for example `darwin/arm64`, from the manifest alone and verify that one archive with the checksum obtained, the other three not being downloaded. — [[87226e51e91b]]

## Edge Cases

- Publish a pre-release tag, then read the mark of the release on `github`, the setting for the mark in the release configuration, and the status in the manifest built for that tag. — [[63a6dc375ac4]], [[b88fe47888d3]]
- Make the signing step fail, then look for a published release and for unsigned archives. — [[d942c8fc3115]]
