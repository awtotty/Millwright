# Interface

Studio's chat-first layout uses Graphite as its only color scheme. There are no
appearance controls or host-status details in navigation. Old browser color/style
preferences are ignored.

Navigation contains the factory picker, New factory, Agent chat, Factory definition
and Settings. Execution details remain on the Factory definition page.

## Browser checks

```sh
pnpm exec playwright install chromium
pnpm test:browser
```

Tests use local build artifacts and intercepted fixture APIs, without a live
server, credentials, model calls or factory changes. Checks cover fixed Graphite
appearance, ignored old preferences, navigation, conversation preservation, agent
settings and mobile overflow. Screenshots are saved under ignored `test-results/`.
