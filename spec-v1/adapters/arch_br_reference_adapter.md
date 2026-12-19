# BrReferenceAdapter

## Responsibilities

- [[1a5996c66cd8]]
- [[d5dc213989b8]]
- [[458f546ea6eb]]
- [[79f0f0c9433e]]
- [[5fd55a97782b]]
- [[9acc45548639]]
- [[7d7ee13c1727]]
- [[0baf9fd47a42]]
- [[021469cede60]]
- [[58a0507c7508]]
- [[2c91606b704e]]
- [[933fc6fd6bfb]]
- [[8e005487c9ca]]

### Export half

- [[48460aec6af4]]
- [[ca0e186aac88]]
- [[b2e01c6e228d]]
- [[d2812a2b512a]]
- [[b819c3abd93d]]
- [[c4ec7db0752b]]
- [[becdbe11663d]]

### Apply half

- [[9c7f527d553c]]
- [[5657a87d00bd]]
- [[f63410328d87]]
- [[fa247de40c9e]]
- [[8ef73d96f558]]
- [[6565bbc4f742]]
- [[2d7173cc15fc]]
- [[cf99287ded21]]
- [[52c205d6b957]]
- [[363ac0db1c8d]]
- [[7364b57e99bd]]
- [[31e6523648b5]]
- [[5313d9905607]]
- [[79ba628ab347]]
- [[1fc87effc1ea]]
- [[802d74d53e9a]]
- [[108c776cb2b4]]
- [[c7d419ceeff3]]
- [[5d4e5f09b11a]]
- [[5b3588553005]]
- [[74a8fd9c60c0]]
- [[a4aafcabf2c4]]
- [[66b64c19e08f]]
- [[eb3f2f6233e0]]
- [[734887cc52ca]]

### Dependencies

- [[1e562b38cb46]]
- [[0391e0078d8d]]
- [[84e087c28b33]]
- [[f8fb9ef8024d]]
- [[0930f7645d50]]
- [[26f649e965fb]]
- [[342cd92b7df0]]
- [[6ea23b136699]]
- [[acaa50d4af11]]

### Changeset Preconditions

- [[904e50b17e74]]
- [[1ca57adcb370]]
- [[c0c812e88ca9]]
- [[3ba0cf389a3c]]
- [[0c1237eecf54]]
- [[ee04881147a9]]
- [[df61ce1c912a]]
- [[a12d1fda7077]]
- [[ee22ad2d0323]]
- [[39f8ce7c60b6]]
- [[60fa5d240bcc]]
- [[61315b93b452]]
- [[233c4ac23100]]
- [[fe7f2be46f08]]
- [[177fd20c36ad]]
- [[0cdeb0057992]]
- [[44335987f7a6]]
- [[7b5c60d25be4]]
- [[4693cfcf403f]]

### Op Processing Loop

- [[e50a445ee73b]]
- [[793bc4242575]]
- [[cd86b48e4d76]]
- [[077eee9e53e2]]
- [[474bdb843f41]]
- [[244d691b02f6]]
- [[3b225b0514a4]]
- [[2288d3ba66e3]]
- [[5ae6205d8354]]
- [[55453201d709]]

#### The shape hole

- [[eb3fef056c7c]]
- [[8eddaa6d3af3]]
- [[8b6d9d48f61b]]
- [[52e76260221b]]
- [[4d99fb3715a5]]

### Substitution Table

- [[8e047c9a4235]]
- [[cbb1d466606c]]
- [[ca852620d2b4]]
- [[5f0c24bd7579]]
- [[2dd6b0692e0f]]
- [[91f0869e009a]]
- [[328cee22b316]]

### The only tracker caller

- [[e6d4a06a8986]]
- [[f771926d35aa]]
- [[2a62b19d4d22]]
- [[9df28012def2]]
- [[3873f43bdb20]]
- [[721b48f743b6]]

### Op Translation

- [[588532b35ce1]]
- [[19de279d7e1e]]

#### `spec_node_kind` → `br --type`

- [[4d65e6469e44]]
- [[178521726a03]]
- [[7f2dfd56ccd9]]
- [[0472bbf24f82]]
- [[b715c6ec7149]]
- [[0238ad07a3a4]]

#### `op.Labels` → `br update --add-label`

- [[e0c372d934a7]]
- [[2dc674272dcc]]
- [[0224553e0c8f]]
- [[a6150e02569b]]
- [[72ef7275fa3f]]
- [[d2256eb89c67]]
- [[efbfa418bab6]]
- [[d2dd97598642]]

#### `op.deps` → `br create --deps`

- [[e79544f9db74]]
- [[3fdec4e2fa02]]

#### retarget op → `br update` + `br dep add`

- [[83489daf16ff]]
- [[85f1418e64c4]]
- [[544b5467201a]]
- [[a23ab775e7fe]]
- [[087858eb431f]]

### Idempotency

- [[3eba7f7fc133]]
- [[6a31aee4a7bb]]
- [[6f75949cace7]]
- [[d432e4d3ff3e]]
- [[6abe67b0bc1f]]
- [[7e3c46100052]]
- [[e125b6cbb5ff]]
- [[291d4e87195d]]
- [[d3db9bee91b3]]
- [[1eb3ae67d5d3]]
- [[cabc41c2e3c6]]

### Receipt Atomicity

- [[79e52ac998d8]]
- [[275e7fc24e07]]
- [[4fc896bc34ab]]
- [[af3d37291804]]
- [[77f8a83ce3fb]]

### Receipt Shape

- [[c21a58b479a1]]
- [[679c5530f749]]
- [[24566006a82e]]
- [[afa0d6379fe3]]
- [[2d410f27b699]]

### Export Shape

- [[2273c18032af]]
- [[6aeecc33180f]]

### Reference-Adapter Limitations

- [[afa97d0bb409]]
- [[42dcec456713]]
- [[63e6bea1957f]]
- [[f64f110277c2]]
- [[3c4000dbfd4f]]
- [[ac0580592195]]
- [[7d2961fc0f4c]]
- [[c29736be1067]]
- [[0ea6ce650643]]

### Header Notice

- [[0faa133b2f1c]]
- [[3823449d77c1]]

### Test Hooks

- [[9cebd27a427f]]
- [[53e8797dbe3b]]
- [[94cbe9754716]]
- [[e42adf3f7a7b]]
- [[c3bc480366d6]]
- [[a361f8c2a9f1]]
- [[01da2a77c25c]]
- [[00f6a0d6211e]]
- [[cba156b7707e]]
- [[c95f6c99c802]]
- [[7e2607153974]]

## Interface

- [[314ac950a4af]]
- [[d276335a7542]]
