# Plan flow

## Data Shapes

### Merkle diff (input)

- [[2f986fe823a8]]
- [[978742bcdc19]]
- [[6a68e9ee563b]]
- [[f224cc96077a]]
- [[055c883710b6]]

### `tasks.json` (input)

- [[c3391fd83e18]]
- [[26b529bd920e]]
- [[04dfe99eb995]]
- [[9d11aac25809]]
- [[c8c8dd055758]]

### [[80afb22dab75]] to [[972faea162a6]]

- [[459945296a82]]
- [[2115811359df]]
- [[c46693ccc50e]]
- [[620482f4c00d]]

### [[972faea162a6]] to [[8aa1ab5ac102]]

- [[35f62b7cbbdd]]
- [[d4ac0265f12d]]
- [[44d9aef7de5c]]
- [[5512bfc063c6]]
- [[7596146b3cd8]]
- [[672da1a3a872]]

### Node-type gate on unmatched changes

- [[b7b3ec935f6a]]
- [[72f7bb5aa6b4]]
- [[7fa540082c4a]]
- [[2f1d3b28b2f4]]
- [[99d971955d71]]
- [[62c8e44c5137]]
- [[1fcef9e1defb]]
- [[c4fd0a11c2dd]]
- [[93764f3aa377]]

### [[8aa1ab5ac102]] to the builder chain

- [[16c977c91acc]]
- [[3eaa080aad7a]]
- [[ebeb28fe54fd]]
- [[e2b63e48fd79]]
- [[e0f413f5ef37]]
- [[468af5a4e300]]
- [[685897957421]]
- [[96efee096d62]]
- [[c89dc67446d2]]
- [[182dc49cce3f]]

### [[c2674677ac57]] reads (input)

- [[a504588d7bbd]]
- [[65dbebc2d4ec]]
- [[a1cac7fb539b]]
- [[9f0b73b67e1e]]
- [[02171eac5c5c]]

### `changeset.json` (output)

- [[1a8a17661ba0]]
- [[a28edcd49553]]
- [[3df35167b575]]
- [[6185744b03c7]]
- [[647d8d77b349]]

## Steps

### Position in the pipeline

- [[c9c5425f7e24]]
- [[091ce0b6b1df]]
- [[c4046355fb0b]]
- [[12bbc90c407d]]
- [[efd0a1ea1692]]
- [[d26a92fa324d]]
- [[6728d60ef5e4]]
- [[66bf9b0e8886]]
- [[c10d6224fa8c]]

### Plan internals

- [[7f1c97494086]]
- [[128f07efaa56]]
- [[8160688d86ca]]
- [[5fc270ea14fe]]
- **Load the inputs.** [[92ae9dab6d6d]] runs, and the plan-relevant list of the resolved profile is read in this step too. — [[f67615d00912]], [[96ff7959d1c5]], [[978742bcdc19]], [[6b8051df27a8]], [[cb6991d7f11a]], [[5bedb3b736b9]], [[d0b6adacab32]], [[c02a5ef417fc]], [[31705aecce5f]], [[01dd196ba794]], [[ddc8d4bdc5c0]]
- **Join the tracker's view.** [[80afb22dab75]] runs, then the join. — [[c8c8dd055758]], [[2115811359df]], [[c46693ccc50e]]
- **Match.** [[972faea162a6]] runs. — [[dd95ffaeb2f5]], [[bcf168f29116]]
- **Classify.** [[8aa1ab5ac102]] runs. — [[327a14a4dae1]], [[d42c4ef94a81]], [[1fcef9e1defb]], [[c4fd0a11c2dd]], [[685897957421]], [[0a4c72cc8575]], [[e0228c872c15]]
- **Order.** [[659abe167891]] and [[4c1146bb7287]] take part. — [[fc4682bc64e1]], [[0cb4d1c400cc]], [[a2e8e2a28706]], [[9fd7d7a854d0]], [[79f9a2c71dee]], [[f044f14d66a7]], [[f91f8031aa75]], [[1395a18d0ae8]]
- **Label.** [[6efd7f8ebdb2]] runs. — [[899e373484ef]], [[ec7d4a665425]], [[6e9e4caa9c42]], [[d0b425d5c9f2]], [[a1cac7fb539b]], [[b66272a58085]], [[4f448db0f150]]
- **Resolve the references.** [[b5bbdc05f7ef]] runs. — [[5db3235c0c39]], [[647d8d77b349]], [[db3dbdf7e188]], [[15b65957eb8c]]
- **Compose and write.** [[4c1146bb7287]] and [[92ae9dab6d6d]] take part. — [[fc6d55595a30]], [[cefc7239381c]], [[0612ae94e66d]], [[6bbf642238c6]], [[05c3a4a6bb76]], [[542e14de5ce0]], [[9468bad3c316]], [[fa1c87489932]], [[6faa5537c0cb]], [[dede8faa99e0]]

### Error paths

- [[f3f3df3ba0ff]]
- [[85fd9da13609]]
- [[e0228c872c15]]
- [[d5ccbcd57d5a]]
- [[48f83a954832]]
- [[79f9a2c71dee]]
- [[f044f14d66a7]]
- [[795ad558a81d]]
- [[0224930d5dd8]]
- [[5db3235c0c39]]
- [[da181f286870]]
- [[6332dd6a602c]]
