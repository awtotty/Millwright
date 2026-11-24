import { it, expect, vi, beforeEach, afterEach } from "vitest";
import { defaultConfig } from "./settings";
it("blocks unconfigured chats and saves validated scoped agent settings", async () => {
  delete process.env.MILLWRIGHT_PROVIDER;
  delete process.env.MILLWRIGHT_MODEL;
  const app = await createApp({
    catalog: async () => [
      {
        provider: "test",
        id: "small",
        name: "Small",
        thinking: ["off"],
        authentication: "subscription",
      },
    ],
  });
  const headers = {
    host: "localhost",
    origin: "http://localhost",
    "content-type": "application/json",
  };
  const blocked = await app.request(
    "http://localhost/api/factories/fml/conversations",
    { method: "POST", headers },
  );
  expect(blocked.status).toBe(400);
  expect((await blocked.json()).error).toContain("Settings");
  const read = await app.request("http://localhost/api/agent-settings", {
    headers,
  });
  const stored = await read.json();
  expect(stored.config.model).toBeNull();
  const save = await app.request("http://localhost/api/agent-settings", {
    method: "PUT",
    headers,
    body: JSON.stringify({
      factoryId: null,
      revision: stored.revision,
      config: { ...defaultConfig, model: { provider: "test", id: "small" } },
    }),
  });
  expect(save.status).toBe(200);
  const fresh = await (
    await app.request("http://localhost/api/agent-settings", { headers })
  ).json();
  expect(fresh.config.model.id).toBe("small");
  const invalid = await app.request("http://localhost/api/agent-settings", {
    method: "PUT",
    headers,
    body: JSON.stringify({
      factoryId: null,
      revision: fresh.revision,
      config: { ...defaultConfig, model: { provider: "test", id: "missing" } },
    }),
  });
  expect(invalid.status).toBe(400);
});
let settingsRoot: string;
beforeEach(async () => {
  settingsRoot = await mkdtemp(join(tmpdir(), "mw-app-settings-"));
  vi.stubEnv("MILLWRIGHT_SETTINGS", join(settingsRoot, "agent.json"));
  vi.stubEnv("MILLWRIGHT_PROVIDER", "test");
  vi.stubEnv("MILLWRIGHT_MODEL", "model");
  vi.stubEnv("MILLWRIGHT_READ_ONLY", "");
  vi.stubEnv("MILLWRIGHT_WORKSPACES", join(settingsRoot, "workspaces"));
});
afterEach(async () => {
  vi.unstubAllEnvs();
  await rm(settingsRoot, { recursive: true, force: true });
});
it("creates discoverable workspaces only through explicit UI requests", async () => {
  const root = await mkdtemp(join(tmpdir(), "mw-create-api-"));
  const previous = process.env.MILLWRIGHT_WORKSPACES,
    readonly = process.env.MILLWRIGHT_READ_ONLY;
  try {
    process.env.MILLWRIGHT_WORKSPACES = join(root, "factories");
    delete process.env.MILLWRIGHT_READ_ONLY;
    const app = await createApp();
    const response = await app.request("http://localhost/api/factories", {
      method: "POST",
      headers: {
        host: "localhost",
        origin: "http://localhost",
        "content-type": "application/json",
      },
      body: JSON.stringify({ id: "new-factory", name: "New factory" }),
    });
    expect(response.status).toBe(201);
    const list = await app.request("http://localhost/api/factories", {
      headers: { host: "localhost" },
    });
    expect(
      (await list.json()).some((f: { id: string }) => f.id === "new-factory"),
    ).toBe(true);
    expect(
      JSON.parse(
        await readFile(
          join(root, "factories/new-factory/factory.json"),
          "utf8",
        ),
      ).workers,
    ).toEqual([]);
    process.env.MILLWRIGHT_READ_ONLY = "1";
    const readOnly = await createApp();
    expect(
      (
        await readOnly.request("http://localhost/api/factories", {
          method: "POST",
          headers: {
            host: "localhost",
            origin: "http://localhost",
            "content-type": "application/json",
          },
          body: JSON.stringify({ id: "denied", name: "Denied" }),
        })
      ).status,
    ).toBe(403);
  } finally {
    if (previous === undefined) delete process.env.MILLWRIGHT_WORKSPACES;
    else process.env.MILLWRIGHT_WORKSPACES = previous;
    if (readonly === undefined) delete process.env.MILLWRIGHT_READ_ONLY;
    else process.env.MILLWRIGHT_READ_ONLY = readonly;
    await rm(root, { recursive: true, force: true });
  }
});
it("advertises direct control by default and allows read-only startup", async () => {
  const previous = process.env.MILLWRIGHT_READ_ONLY;
  try {
    delete process.env.MILLWRIGHT_READ_ONLY;
    let app = await createApp();
    let r = await app.request("http://localhost/api/factories/fml", {
      headers: { host: "localhost" },
    });
    expect((await r.json()).capabilities.writeSources).toBe(true);
    process.env.MILLWRIGHT_READ_ONLY = "1";
    app = await createApp();
    r = await app.request("http://localhost/api/factories/fml", {
      headers: { host: "localhost" },
    });
    const data = await r.json();
    expect(data.capabilities.writeSources).toBe(false);
    expect(data.capabilities.directSchedules).toBe(false);
  } finally {
    if (previous === undefined) delete process.env.MILLWRIGHT_READ_ONLY;
    else process.env.MILLWRIGHT_READ_ONLY = previous;
  }
});
import { mkdtemp, writeFile, readFile, rm } from "node:fs/promises";
it("requires separate approval and verifies a disposable HTTP schedule change", async () => {
  const root = await mkdtemp(join(tmpdir(), "mw-approval-"));
  const config = process.env.MILLWRIGHT_CONFIG,
    cron = process.env.MILLWRIGHT_CRONTAB_FILE;
  try {
    process.env.MILLWRIGHT_CONFIG = join(root, "factory.json");
    process.env.MILLWRIGHT_CRONTAB_FILE = join(root, "crontab");
    await writeFile(
      process.env.MILLWRIGHT_CONFIG,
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
              script: "/test/worker",
            },
          ],
        },
      ]),
    );
    await writeFile(
      process.env.MILLWRIGHT_CRONTAB_FILE,
      "*/5 * * * * /test/worker # retained\n",
    );
    const app = await createApp();
    const headers = {
      host: "localhost",
      origin: "http://localhost",
      "content-type": "application/json",
    };
    const r = await app.request(
      "http://localhost/api/factories/test/proposals",
      {
        method: "POST",
        headers,
        body: JSON.stringify({ workerId: "worker", schedule: "*/10 * * * *" }),
      },
    );
    expect(r.status).toBe(200);
    const p = await r.json();
    expect(
      await readFile(process.env.MILLWRIGHT_CRONTAB_FILE, "utf8"),
    ).toContain("*/5");
    expect(
      (
        await app.request(
          "http://localhost/api/proposals/" + p.id + "/approve",
          { method: "POST", headers },
        )
      ).status,
    ).toBe(403);
    const approved = await app.request(
      "http://localhost/api/proposals/" + p.id + "/approve",
      {
        method: "POST",
        headers: { ...headers, "x-millwright-approval": "confirm-schedule" },
      },
    );
    expect((await approved.json()).status).toBe("applied");
    expect(await readFile(process.env.MILLWRIGHT_CRONTAB_FILE, "utf8")).toBe(
      "*/10 * * * * /test/worker # retained\n",
    );
  } finally {
    if (config === undefined) delete process.env.MILLWRIGHT_CONFIG;
    else process.env.MILLWRIGHT_CONFIG = config;
    if (cron === undefined) delete process.env.MILLWRIGHT_CRONTAB_FILE;
    else process.env.MILLWRIGHT_CRONTAB_FILE = cron;
    await rm(root, { recursive: true, force: true });
  }
});
import { tmpdir } from "node:os";
import { join } from "node:path";
it("reloads inventory without restarting the app", async () => {
  const root = await mkdtemp(join(tmpdir(), "mw-api-"));
  const previous = process.env.MILLWRIGHT_CONFIG;
  try {
    process.env.MILLWRIGHT_CONFIG = join(root, "factory.json");
    const factory = {
      id: "dynamic",
      name: "Dynamic",
      hostId: "local",
      workers: [],
      connections: [],
    };
    await writeFile(process.env.MILLWRIGHT_CONFIG, JSON.stringify([factory]));
    const app = await createApp();
    const request = () =>
      app.request("http://localhost/api/factories/dynamic", {
        headers: { host: "localhost" },
      });
    expect((await (await request()).json()).workers).toHaveLength(0);
    await writeFile(
      process.env.MILLWRIGHT_CONFIG,
      JSON.stringify([
        {
          ...factory,
          workers: [
            {
              id: "new-worker",
              name: "New worker",
              purpose: "Test",
              script: join(root, "script"),
            },
          ],
        },
      ]),
    );
    expect((await (await request()).json()).workers[0].id).toBe("new-worker");
    await writeFile(process.env.MILLWRIGHT_CONFIG, JSON.stringify([factory]));
    expect((await (await request()).json()).workers).toHaveLength(0);
  } finally {
    if (previous === undefined) delete process.env.MILLWRIGHT_CONFIG;
    else process.env.MILLWRIGHT_CONFIG = previous;
    await rm(root, { recursive: true, force: true });
  }
});
vi.mock("./agent.ts", () => ({
  newSession: async () => {
    let listener: (e: any) => void = () => {};
    return {
      model: "test/model",
      session: {
        messages: [],
        subscribe: (fn: any) => {
          listener = fn;
          return () => {};
        },
        prompt: async () => {
          listener({
            type: "tool_execution_start",
            toolName: "observeFactory",
          });
          listener({
            type: "message_update",
            assistantMessageEvent: {
              type: "text_delta",
              delta: "Observed factory [observation].",
            },
          });
        },
        abort: async () => {},
        dispose: () => {},
      },
    };
  },
}));
import { createApp } from "./app.ts";
const headers = {
  host: "localhost",
  origin: "http://localhost",
  "content-type": "application/json",
};
it("rejects remote hosts and cross-origin requests", async () => {
  const app = await createApp();
  expect(
    (
      await app.request("http://evil.example/api/factories", {
        headers: { host: "evil.example" },
      })
    ).status,
  ).toBe(403);
  expect(
    (
      await app.request("http://localhost/api/factories", {
        headers: { host: "localhost", origin: "http://evil.example" },
      })
    ).status,
  ).toBe(403);
});
it("lists local registrations without agent creation", async () => {
  const app = await createApp();
  const r = await app.request("http://localhost/api/factories", { headers });
  expect(r.status).toBe(200);
  expect((await r.json())[0].id).toBe("fml");
});
it("streams Pi text and tool activity as AI SDK UI events", async () => {
  const app = await createApp();
  const r = await app.request(
    "http://localhost/api/factories/fml/conversations",
    { method: "POST", headers },
  );
  const { id } = await r.json();
  const response = await app.request(
    "http://localhost/api/conversations/" + id + "/messages",
    {
      method: "POST",
      headers,
      body: JSON.stringify({
        messages: [
          { role: "user", parts: [{ type: "text", text: "Explain factory" }] },
        ],
      }),
    },
  );
  expect(response.status).toBe(200);
  expect(response.headers.get("content-type")).toContain("text/event-stream");
  const stream = await response.text();
  expect(stream).toContain("text-delta");
  expect(stream).toContain("Observed factory");
  expect(stream).toContain("observeFactory");
  expect(stream).toContain("[DONE]");
});
it("rejects missing conversations and invalid messages", async () => {
  const app = await createApp();
  const r = await app.request(
    "http://localhost/api/conversations/missing/messages",
    { method: "POST", headers, body: "{}" },
  );
  expect(r.status).toBe(404);
});
it("deletes a conversation so it cannot be reused", async () => {
  const app = await createApp();
  const r = await app.request(
    "http://localhost/api/factories/fml/conversations",
    { method: "POST", headers },
  );
  const { id } = await r.json();
  await app.request("http://localhost/api/conversations/" + id, {
    method: "DELETE",
    headers,
  });
  const missing = await app.request(
    "http://localhost/api/conversations/" + id + "/messages",
    { method: "POST", headers, body: "{}" },
  );
  expect(missing.status).toBe(404);
});
