# Classification tests

## Setup

- [[d1c9f0ed624c]]
- [[e2c0d4c23104]]
- [[60ff46cefeff]]
- [[b79bf9d58e34]]
- [[5f2417058b9d]]
- [[a16213088be5]]
- [[6a5d55a7992e]]
- [[56579ea87d0d]]
- [[fa82a6eb4d3e]]
- [[457046ab7d4c]]
- [[b23ebdbede24]]

## Scenarios

### S6: A retarget's recomputed deps, applied add-only

- [[53d76dc6b91a]]
- Assert the retarget op's `deps` carries `{"ref":"op","op_id":"<Y op>"}` and `{"ref":"task","task_id":"<Z's task>"}`, per an in-batch dep, its precedence over a fold pairing, a live fold pairing and the two ref shapes. — [[a16213088be5]], [[d5a14d633be9]], [[480e65455489]], [[bedcee517e80]], [[861100c4e231]]
- Add a dep whose fold pairing names a task absent from the artifact; assert the op carries no ref for it, per a dep on an unlisted task. — [[96f049f7bd95]]
- Add a dep neither in the batch nor in the fold; assert the plan error naming its spec_node_id, per a dep with no pairing and the error naming it. — [[42ae5ab1bf28]], [[2361be2aa3b5]]
- Assert nothing in the op removes a dep, per no dep removal. — [[4d347998bb0d]]

### S7: A retarget's modified-event label

- [[309b991dce89]]
- Assert each retarget op's `labels` array holds exactly one entry, per the label's place and its derivation, and that the two ops' labels differ, per distinct labels. — [[5c1474d430e2]], [[309b991dce89]], [[9948beb9f2be]]

### S8: A retarget's absent parent, priority and body

- [[eeeb10b91184]]
- Assert `parent`, `priority` and `body` are absent from the retarget op, and that the create ops in the same batch carry the parent and the priority of the priority walk, its minimum and its fallback. — [[eeeb10b91184]], [[2bd276dbc1a5]], [[73b5c28822ef]], [[4ed3f64d9f37]]

### S10: The four fates of a described component's hash

- [[cefc0fcc35ed]]
- **In-batch create**: test_section T describes components X and Y, all three fresh creates in one batch. Assert T's create op carries `{"ref":"op"}` deps on X's and Y's ops and that both component ops precede T's, per a test task waiting for its components and the sorter's order. — [[f1e5db816e2e]], [[32659449120a]]
- **Live fold pairing**: Y instead has a task the artifact lists as open. Assert T's dep on Y is `ref:task`, per a live paired task. — [[bedcee517e80]]
- **Pairing absent from the artifact**: Y's task is not listed. Assert T's op carries no ref for Y and the run reports no error, per a dep on an unlisted task. — [[96f049f7bd95]]
- **No pairing at all**: Y has never been tracked. Assert the plan error naming Y's spec_node_id, not a silent drop, per a dep with no pairing and the error naming it. — [[42ae5ab1bf28]], [[2361be2aa3b5]]
- Retarget T in a batch that re-mints a described component and assert T's op gains a `ref:op` dep on the successor, per describes as deps, a retarget's recomputed deps and add-only application. — [[a16213088be5]], [[f4b4be01b894]], [[6b1d6a2c5831]], [[53d76dc6b91a]]
