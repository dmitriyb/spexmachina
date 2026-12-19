# Refresh mode tests

## Setup

- [[1465fa0feb5a]]
- [[443153a90fb2]]
- [[ea52585be566]]
- [[144c0afcf094]]
- [[7d594491d256]]
- [[e137a33c3299]]
- [[147c94ed22af]]
- [[a015715185b1]]
- [[d052682b6b64]]
- [[aa21198c689c]]
- [[986e48e441cd]]
- [[f204eb8b8374]]
- [[5daa9a3fb913]]
- [[ddcde4ff3dd5]]
- [[433efe14157e]]
- [[c24c2e9f6f92]]
- [[3e8cfe4e17ab]]
- [[7c46da0ffee7]]
- [[4793013ef297]]
- [[6a1891f985c4]]
- [[aefb94bf3427]]
- [[6792705ac1f0]]
- [[b7b882eeab36]]
- [[2904357154b1]]

## Scenarios

### Checks drifted content leaves and the snapshot rewrite

- [[92be788169fe]]
- [[e1aa7e97911a]]
- **When** `runIngest("--mode", "refresh", "--changeset", "...", "--receipts", "...")` is called — [[f9033352c13f]], [[3589714e50f8]]
- **Then** the exit code is checked against the refresh exit code — [[9b00a84f8aca]]
- **And** the new [[c2674677ac57]] lines are checked against one event per entry, before and after hashes and the refresh receipt — [[ff762c98c906]], [[92be788169fe]], [[830223908dde]]
- **And** the receipt's stamp is checked against the --git-head stamp, with and without the flag — [[e4313fa9ec14]]
- **And** the pre-existing [[c2674677ac57]] lines are compared byte-for-byte against existing lines unaltered — [[e3eab439b556]]
- **And** the snapshot is compared with the current spec state against the snapshot rewrite — [[e1aa7e97911a]]

### Checks an absorbed addition

- [[7c72e4734708]]
- **When** `runIngest("--mode", "refresh", ...)` is called — [[f9033352c13f]], [[3589714e50f8]]
- **Then** the exit code is checked against the refresh exit code — [[9b00a84f8aca]]
- **And** the new [[c2674677ac57]] lines are checked against the added event and the refresh receipt — [[7c72e4734708]], [[830223908dde]]
- **And** the snapshot is compared with the current spec state against the snapshot rewrite — [[e1aa7e97911a]]

### Checks an absorbed removal and no pairing gate

- [[bbe3f5ddfabb]]
- **When** `runIngest("--mode", "refresh", ...)` is called — [[f9033352c13f]], [[3589714e50f8]]
- **Then** the exit code is checked against the refresh exit code — [[9b00a84f8aca]]
- **And** the new [[c2674677ac57]] lines are checked against the removed event and the refresh receipt — [[7c72e4734708]], [[830223908dde]]
- **And** the snapshot is searched for the removed node against the snapshot rewrite — [[e1aa7e97911a]]

### Checks the default profile's structural set

- [[dd5d93a9cae9]]
- **When** `runIngest("--mode", "refresh", ...)` is called — [[f9033352c13f]], [[3589714e50f8]]
- **Then** the exit code is checked against the refresh exit code — [[9b00a84f8aca]]
- **And** the six new events and their receipt are checked against added and removed events, requirement and api nodes and the refresh receipt — [[7c72e4734708]], [[da433bc854cc]], [[830223908dde]]
- **And** the snapshot is compared with the current spec state against the snapshot rewrite — [[e1aa7e97911a]]

### Checks the module envelope refusal

- [[1a50aefff6c9]]
- **When** `runIngest("--mode", "refresh", ...)` is called — [[f9033352c13f]], [[3589714e50f8]]
- **Then** the exit code and stderr are checked against the refusal, the fixed rule, the structured error on stderr and the named entries — [[1a50aefff6c9]], [[febe455ff339]], [[6a8676257e8a]], [[247ac4369c4b]], [[5782dbd668b8]]
- **And** the [[c2674677ac57]] and the snapshot are compared byte-for-byte against a refusal writes nothing — [[6a8676257e8a]]

### Checks the no-drift no-op

- [[67634952ab27]]
- **When** `runIngest("--mode", "refresh", ...)` is called — [[f9033352c13f]], [[3589714e50f8]]
- **Then** the exit code and stdout are checked against the refresh exit code and success on a clean spec — [[9b00a84f8aca]], [[6dafd94f94aa]]
- **And** the [[c2674677ac57]] and the snapshot are compared byte-for-byte against the no-drift no-op, no empty receipt and neither file written — [[67634952ab27]], [[cdf9f3022191]]

### Checks the refresh re-run

- [[111a3d9a867b]]
- **When** `runIngest("--mode", "refresh", ...)` is called again immediately, without spec edits between runs — [[f9033352c13f]], [[111a3d9a867b]]
- **Then** the exit code is checked against the refresh exit code — [[9b00a84f8aca]]
- **And** both files are compared byte-for-byte with their state after the first run against the refresh re-run and re-runs append nothing — [[111a3d9a867b]], [[59ce64658966]]

### Checks the pathway for drift owing no task work against a normal run

- [[c49694af1a45]]
- **When** a normal-mode `runIngest` is run with a complete-status receipts file containing the added component's create receipt — [[db90eb607bcb]], [[2b5158af774b]]
- **Then** the new [[c2674677ac57]] lines are checked against the create pairing and ok ops append, the snapshot against the complete-status write, and the [[c2674677ac57]] is searched for an event of the drifted leaf against the pathway for drift owing no task work — [[7b48e297f935]], [[f68edb74575f]], [[ae675040e4f4]], [[c49694af1a45]]
- **And in a separate scenario**, the same fixture with the drift reverted and no new component is refreshed and checked against the no-drift no-op — [[67634952ab27]]

### Checks the profile's absorbable table

- [[d24cb60f0334]]
- **When** `runIngest("--mode", "refresh", ...)` is called on each — [[f9033352c13f]], [[3589714e50f8]]
- **Then** the absorbed entries of both runs are compared against the profile's absorbable table and the default profile's structural set — [[d24cb60f0334]], [[dd5d93a9cae9]]
- **And** with a profile declaring an `endpoint` type and no absorbable entry for it, an added endpoint is checked against the structural gate — [[5f07bcccb5aa]]
- **And** with a profile that declares `component` absorbable on removal only, an added and a removed component are checked against the structural gate and the profile's absorbable table — [[5f07bcccb5aa]], [[d24cb60f0334]]

## Edge Cases

### Checks the bootstrap guard

- [[9a1a5778fcd1]]
- **When** `runIngest("--mode", "refresh", ...)` is called — [[f9033352c13f]], [[3589714e50f8]]
- **Then** the exit code and stderr are checked against the bootstrap guard and the completed cycle it requires — [[9a1a5778fcd1]], [[40bc9841a05c]]
- **And** both files are compared byte-for-byte against a refusal writes nothing — [[6a8676257e8a]]

### Checks empty inputs

- [[ec2b7739f7de]]
- **When** `runIngest("--mode", "refresh", ...)` is called — [[f9033352c13f]], [[3589714e50f8]]
- **Then** the exit code and stderr are checked against empty inputs — [[ec2b7739f7de]]

### Checks the one commit boundary

- [[3201310da390]]
- **When** `runIngest("--mode", "refresh", ...)` is called — [[f9033352c13f]], [[3589714e50f8]]
- **Then** the exit code, the [[c2674677ac57]]'s content and stderr's named step are checked against the one commit boundary and atomic writes — [[3201310da390]], [[820e9b5ed38c]]
