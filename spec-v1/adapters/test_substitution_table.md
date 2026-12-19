# Substitution table tests

## Setup

- [[8e047c9a4235]]
- [[8ef73d96f558]]
- [[2ed8b87a6de0]]
- [[7a8814e2cb3b]]
- [[9cebd27a427f]]
- [[3ac125d2234e]]
- [[7511a27c2d02]]
- [[8b88c178ab79]]
- [[9cebd27a427f]]
- [[0010ee3be917]]
- [[7e12cec3fa80]]
- [[9cebd27a427f]]
- [[3e57b38b63c1]]
- [[2486eeea48e8]]
- [[52c205d6b957]]
- [[2d7173cc15fc]]
- [[6762e95c48a3]]
- [[45eb6af8fe24]]
- [[56cb78c0068b]]
- [[cbb1d466606c]]
- [[8f6602fd972f]]
- [[0eacfb35db1c]]

### Helpers

- [[e507d72e5116]]
- [[7511a27c2d02]]
- [[f068aeaa5a65]]
- [[d835d15dcdf8]]
- [[b82ff012c910]]

### Fixtures

- [[583d5d8fbb09]]
- [[9a07f615c146]]
- [[1667a94c24cf]]
- [[5cddb1fb8f7d]]
- [[5f35e79e570b]]
- [[df806c48e459]]

## Scenarios

### Linear chain: A → B → C

- [[69add078ddbf]]
- Expected: br invocations: — [[cd86b48e4d76]], [[19de279d7e1e]], [[8ef73d96f558]]
- [[103cb5f249af]]

### Parent ref:op

- [[cc9dd85977be]]
- Expected: the component's `br create` carries `--parent br-50`. — [[3fdec4e2fa02]]

### Mixed refs in one op's deps

- Expected: `br create ... --deps blocked-by:br-200 --deps blocked-by:br-77`. — [[19de279d7e1e]], [[e79544f9db74]]

### Errored dependency

- Expected: op-component-e5f6a1b2c3d4's receipt reads `status=error` and `"dependency op-component-d4e5f6a1b2c3 errored; cannot resolve op ref"`, and the mock's log holds no `br create` for it. — [[fe7f2be46f08]], [[60fa5d240bcc]], [[55453201d709]]

### Dependency on an idempotent re-match

- Expected: op-component-e5f6a1b2c3d4's `br create` carries `--deps blocked-by:br-10`. — [[19de279d7e1e]], [[5f0c24bd7579]], [[8ef73d96f558]]

### Forward ref before the table has an entry

- Expected: op-component-b2c3d4e5f6a1's receipt reads `status=error` and `"dep ref: dependency op-component-a1b2c3d4e5f6 not yet resolved"`; no fixture exercises this case. — [[177fd20c36ad]], [[60fa5d240bcc]], [[d76b5585de96]]

### A v3 ref shape

- Expected: op-component-b2c3d4e5f6a1's receipt reads `status=error` and `unknown ref kind: <the v3 discriminator>`, and the mock's log holds no call for it. — [[3b225b0514a4]], [[233c4ac23100]], [[60fa5d240bcc]], [[55453201d709]]
