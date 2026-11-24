import { serve } from "@hono/node-server";
import { serveStatic } from "@hono/node-server/serve-static";
import { createApp } from "./app.ts";
const app = await createApp();
app.use("/*", serveStatic({ root: "./dist" }));
const port = Number(process.env.PORT || 4310);
serve({ fetch: app.fetch, hostname: "127.0.0.1", port }, () =>
  console.log("Millwright: http://127.0.0.1:" + port),
);
