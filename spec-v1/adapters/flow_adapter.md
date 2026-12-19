# Adapter flow

## Steps

### Export, before plan

- Before plan, the export half reads the tracker's listing. — [[d276335a7542]], [[5fd55a97782b]]
- It keeps the in-flight tasks, projects each one and writes `tasks.json`, which plan reads. — [[48460aec6af4]], [[9acc45548639]], [[7d7ee13c1727]]

### Apply, after plan

- After plan, the apply half reads `changeset.json` and checks its envelope. — [[ea9d14253536]], [[58a0507c7508]], [[904e50b17e74]]
- It processes the ops in order: for each op it resolves refs, runs the create check or the close check, runs the `br` subcommand and records the receipt entry. — [[e50a445ee73b]], [[fa247de40c9e]], [[363ac0db1c8d]], [[7364b57e99bd]], [[0baf9fd47a42]], [[108c776cb2b4]]
- It derives the top-level status and writes `receipts.json` once, after the last op, for ingest. — [[5d4e5f09b11a]], [[275e7fc24e07]], [[021469cede60]], [[4fc896bc34ab]], [[c21a58b479a1]]
