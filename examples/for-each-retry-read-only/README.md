# for-each-retry-read-only

Shows three local-runner features together:

- `for_each` + `do` sequential expansion
- step retry (`retry.max_attempts`, `retry.delay_ms`)
- read-only policy with explicit capability override (`policy.read_capabilities`)

Run:

```bash
mw run --input '{"items":["a","b"]}' examples/for-each-retry-read-only/factory.mw.json
```

Or directory form:

```bash
mw run --input '{"items":["a","b"]}' examples/for-each-retry-read-only
```
