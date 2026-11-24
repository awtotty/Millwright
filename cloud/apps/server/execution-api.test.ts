import { it, expect, vi } from "vitest";
import { mkdtemp, mkdir, writeFile, readFile, rm } from "node:fs/promises";
import { join } from "node:path";
import { tmpdir } from "node:os";
import { createApp } from "./app";
it("shares snapshot/revision semantics over HTTP and denies inspection-mode writes", async () => {
  const root = await mkdtemp(join(tmpdir(), "mw-exec-api-"));
  try {
    vi.stubEnv("MILLWRIGHT_CONFIG", join(root, "registry.json"));
    vi.stubEnv("MILLWRIGHT_SETTINGS", join(root, "agent.json"));
    vi.stubEnv("MILLWRIGHT_WORKSPACES", join(root, "workspaces"));
    vi.stubEnv("MILLWRIGHT_READ_ONLY", "");
    const state = join(root, "state");
    await mkdir(join(state, "queue"), { recursive: true });
    await writeFile(
      join(root, "registry.json"),
      JSON.stringify([
        {
          id: "test",
          name: "Test",
          hostId: "local",
          workers: [
            {
              id: "worker",
              name: "Worker",
              purpose: "Test",
              script: join(root, "worker.sh"),
              state,
              pausePaths: [join(state, "paused")],
              execution: {
                kind: "local-files",
                pausePath: join(state, "paused"),
              },
            },
          ],
        },
      ]),
    );
    const headers = {
      host: "localhost",
      origin: "http://localhost",
      "content-type": "application/json",
    };
    const app = await createApp();
    const endpoint = "http://localhost/api/factories/test/execution";
    let snapshot = await (await app.request(endpoint, { headers })).json();
    const revision = snapshot.workers[0].dispatch.revision;
    const paused = await app.request(endpoint + "/worker/dispatch", {
      method: "POST",
      headers,
      body: JSON.stringify({ paused: true, revision }),
    });
    expect(paused.status).toBe(200);
    expect((await paused.json()).ownPaused).toBe(true);
    expect(await readFile(join(state, "paused"), "utf8")).toBe("");
    expect(
      (
        await app.request(endpoint + "/worker/dispatch", {
          method: "POST",
          headers,
          body: JSON.stringify({ paused: false, revision }),
        })
      ).status,
    ).toBe(409);
    vi.stubEnv("MILLWRIGHT_READ_ONLY", "1");
    const readOnly = await createApp();
    expect(
      (
        await readOnly.request(endpoint + "/worker/dispatch", {
          method: "POST",
          headers,
          body: JSON.stringify({ paused: false, revision }),
        })
      ).status,
    ).toBe(403);
  } finally {
    vi.unstubAllEnvs();
    await rm(root, { recursive: true, force: true });
  }
});
