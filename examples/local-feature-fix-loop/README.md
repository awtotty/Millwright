# local-feature-fix-loop

Mission-style local execution loop driven by a prewritten implementation plan doc.

This bundle does **not** plan work. You provide `plan_doc_path`, and it executes features sequentially.

Flow per feature:
1. implement
2. /pr-review
3. parse PASS/FAIL
4. address feedback if FAIL

## Required input

- `repo_path`: local repository to modify
- `plan_doc_path`: path to your authored implementation plan doc

## Run

```bash
mw run --input '{"repo_path":"/workspace/your-repo","plan_doc_path":"/workspace/your-repo/docs/implementation-plan.md"}' ./examples/local-feature-fix-loop/factory.mw.json
```

Or use sample input:

```bash
mw run ./examples/local-feature-fix-loop
```
