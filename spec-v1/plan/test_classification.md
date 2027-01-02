# Classification tests

## Setup

- [[bf9d4f1e2e73]]
- [[243f76b66297]]
- [[c4cd805ba317]]
- [[2cbae0581ad8]]
- [[95aa7b53475b]]
- [[78386fc6ba07]]

### Dependency collection

- [[685897957421]]
- [[8dfe7f37d182]]
- [[c65cc5b6c0c5]]

## Scenarios

### S6: Recomputed deps of a retarget

- Take a retarget action for component X whose `uses` now names Y, an in-batch create, and Z, a task that the artifact lists as `open`. Look in the op's `deps` for `{"ref":"op","op_id":"<Y op>"}` and `{"ref":"task","task_id":"<Z's task>"}`. — [[5db3235c0c39]], [[647d8d77b349]], [[935f6a6b8cbe]]
- Give X a dep whose fold pairing names a task absent from the artifact, and search the op's `deps` for it. — [[5db3235c0c39]]
- Give X a dep that is neither in the batch nor in the fold, and read the error of the run. — [[5db3235c0c39]]
- Search the retarget op for anything that expresses the removal of a dep that the task already carries in the tracker and no longer needs. — [[68ebe051c0c3]]

### S7: Modified-event label of a retarget

- Take a batch that carries two retarget actions for the same run's `git_head`. Count the entries of each retarget op's `labels` array, read the eid of the label beside the op's `op_id`, and compare the labels of the two ops. — [[4f448db0f150]], [[6e9e4caa9c42]]

### S8: Priority and parent beside a retarget

- Take a batch that carries one retarget action alongside create ops whose `implements → preq_id → priority` chain resolves, and look for the fields `parent` and `priority` in the retarget op. — [[3df35167b575]]
- Read `parent` and `priority` on the create ops of the same batch, and assert that they still resolve exactly as in a batch without a retarget. — [[15b65957eb8c]], [[806f87442fcb]], [[da181f286870]], [[c344c64fb85f]], [[a9fc14dbd10a]]

### S10: Precedence over the `describes` deps of a test task

- [[5583fc946199]]
- Take a test section T that describes the components X and Y, and vary the fate of Y's hash over its four fates, one fixture arm each: an in-batch create, a task that the artifact lists as `open`, a pairing whose task the artifact does not list, and no pairing at all. — [[5db3235c0c39]]
- In-batch create: X, Y and T are all three fresh creates in one batch. Look in the `deps` of T's create op for `{"ref":"op"}` deps on X's and Y's ops, and compare the place at which [[659abe167891]] emits T's op with the places of both component ops. — [[5db3235c0c39]], [[f5a28ea488e3]], [[6b30ee8a7518]]
- Live fold pairing: Y instead has a task that the artifact lists as `open`. Read the shape of the ref, `ref:task` or `ref:op`, that T's dep on Y resolves to. — [[5db3235c0c39]]
- Pairing absent from the artifact: Y's task is not listed. Search T's op for a ref for Y, and read the errors of the run. — [[5db3235c0c39]]
- No pairing at all: Y has never been tracked by any event of the [[c2674677ac57]]. Assert the error itself, not a silent drop of the dep. — [[5db3235c0c39]]
- Retarget T in a batch that re-mints a component that T describes, and compare the refs in the `deps` of T's op with the `op_id` of the component's successor. — [[c1c48ac91a2c]], [[685897957421]], [[5db3235c0c39]], [[68ebe051c0c3]]

## Edge Cases

- [[8c836af24976]]
