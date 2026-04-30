# Naming: millwright / mw

The project will rename from `orc` to **millwright**.

A millwright builds, assembles, and maintains mills and factory machinery. The millwright protocol defines portable software factories that compose deterministic and agentic work. The metaphor is a strong fit: the protocol is literally the craft of defining and running software factories.

## Names

| Concept | Name |
|---|---|
| Protocol name | millwright |
| CLI binary | `mw` |
| Go SDK package | `millwright` (`mw` as short alias) |
| Schema URLs | `https://millwright.dev/schemas/v0.1/...` |
| File convention | `review.millwright.json`, `review.factory.millwright.json` |
| Protocol version field | `"millwright": "0.1"` (replaces `"orc": "0.1"`) |

## CLI examples

```bash
mw run ./review.factory.millwright.json
mw validate ./review.millwright.json
mw schema Blueprint
mw normalize --write ./review.millwright.json
```

## Rationale

- `millwright` is the literal description of what the protocol/library does — define, assemble, and maintain software factories.
- `mw` is short for the CLI (2 chars), easy to type, and works as an alias.
- "millwright factory" is natural language, not redundant like "mill factory."
- No meaningful dev tools namespace collision.
- The `mw` alias is disconnected from `millwright` at first glance, but it's a standard abbreviation pattern that becomes learnable quickly.

## Scope of rename

This is a large mechanical change across:

- Go module path (`github.com/millwright/millwright` or similar)
- Go package name (`mw` or `millwright`)
- CLI binary name (`mw`)
- Schema `$id` URLs
- Protocol version field (`"orc"` → `"millwright"`)
- All documentation
- All example files
- AGENTS.md
- README

This should be done as a single coordinated rename when the timing is right.