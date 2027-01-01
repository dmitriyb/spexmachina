# Authoring flow

## Data Shapes

### Into a worker

- [[ff90437d6a56]]
- [[4eaaef155dfe]]
- [[d67c3148930d]]
- [[c8d388ece038]]
- [[0a9bc7ff9c0d]]
- [[6bd44f3451a1]]
- [[ad3567cfded6]]
- [[ead506728583]]
- [[dffca53a96a5]]

### Out of the reporter

- [[37c5deee1a78]]
- [[0bee983505b3]]

## Steps

- [[02028bb0c29c]]

### 0. Migrate, adopters only

- For adopters only, a spec from an earlier format version goes through [[e205f67eb446]] before anything else. — [[ab32a4120b93]], [[9df4450e7b6d]], [[6a189d288802]]

### 1–2. Read the profile

- [[1f9fec7c42f6]] gets the resolved profile from [[62468f3bab3c]] before the first node is declared. — [[6a189d288802]], [[b734f4fdb3cc]], [[59f5c9ed0e0d]], [[738e732d8c9f]]

### 3. Declare nodes

- Each node in the proposal's impact table becomes one [[e4ce2bde9c43]]. — [[ff90437d6a56]], [[6a189d288802]], [[a3e6ca4581a2]]
- At this step too, a changed value on a node that exists, as a requirement's description, a priority or a pending mark removed, goes through [[1aaff8ac0ae3]], a retired node through [[d0f7520b4171]] and a renamed node through [[1035b507e2d9]]. — [[2dd363160994]], [[6a189d288802]], [[386553cb27cd]], [[d7ee136bfe1c]], [[5320fd149eff]]

### 4. Wire edges

- After the nodes are declared, edges are wired with [[b0aa34fa5593]] and removed with [[b2f2dd8e0dfc]]. — [[6a189d288802]], [[32a1f53e0cb8]], [[7ae01c66a21b]], [[546b5103bee3]], [[665241732927]], [[b04567147268]], [[fe9569aedbbc]]

### 5. Scaffold leaves

- After the edges are wired, [[eecc2fb02918]] serves a node whose leaf was deleted, or an adopter's node that never had one. — [[ead506728583]], [[1ae688b57831]], [[6a189d288802]]

### Every write, steps 0 and 3 to 5

- The worker, be it [[cb8ef2b70999]], [[14b673e2a502]], [[e26d5ac76610]], [[b1a81efbd240]] or [[b9b80a158949]], hands [[b9e7b96f6aa7]] the before-and-after pair and the resolved profile, [[b9e7b96f6aa7]] answers [[1f9fec7c42f6]] with a refusal or an acceptance, and on an acceptance the worker writes its after-state to `spec/` on disk. — [[27c6719a46d6]], [[ad145d23a017]], [[91c9675f6b59]], [[37c5deee1a78]], [[0bee983505b3]], [[054aad550ebf]]

### 6. Write prose

- In a module that carries a units file, each statement of the prose goes in as a unit through [[e4ce2bde9c43]] with `--type claim`. — [[5212367753e5]], [[2417f45a6091]]

### 7–8. Validate and loop

- At step 7, after the prose is written, [[528f91e5fb7d]] runs over the tree and closes the loop; at step 8 each of its findings goes back to [[1f9fec7c42f6]] as the next command, until the report is green and [[d487fc9c4fa5]] reports `errors: []`. — [[e29dcf19b5f5]]
