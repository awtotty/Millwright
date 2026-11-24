import { Hono } from "hono";
import { bodyLimit } from "hono/body-limit";
import { createUIMessageStream, createUIMessageStreamResponse } from "ai";
import { z } from "zod";
import { loadFactories } from "../../packages/factory/index.ts";
import { newSession, type Conversation } from "./agent.ts";
import {
  ScheduleChanges,
  cronStore,
} from "../../packages/factory/schedules.ts";
import { localAdapter } from "../../packages/factory/adapter.ts";
import {
  FactoryControl,
  type WriteControl,
} from "../../packages/factory/control.ts";
import {
  createWorkspace,
  workspaceRoot,
} from "../../packages/factory/workspaces.ts";
import { join } from "node:path";
import { createOwnedWorker } from "../../packages/factory/workspace-worker.ts";
import { AgentSettings, SettingsError, agentConfigSchema } from "./settings";
import { modelCatalog } from "./models";
export async function createApp({
  catalog = modelCatalog,
}: { catalog?: typeof modelCatalog } = {}) {
  const settings = new AgentSettings();
  const app = new Hono();
  let factories = await loadFactories();
  const conversations = new Map<string, Conversation>();
  app.use("/api/*", bodyLimit({ maxSize: 64000 }));
  app.use("*", async (c, next) => {
    const host = c.req.header("host") || "";
    const origin = c.req.header("origin");
    if (
      !/^(localhost|127\.0\.0\.1)(:\d+)?$/.test(host) ||
      (origin && origin !== "http://" + host)
    )
      return c.json({ error: "Local same-origin requests only" }, 403);
    c.header("X-Content-Type-Options", "nosniff");
    c.header("Referrer-Policy", "no-referrer");
    await next();
  });
  app.onError((err, c) =>
    c.json(
      {
        error:
          err instanceof SettingsError
            ? err.message
            : err instanceof z.ZodError
              ? "Invalid request"
              : "Operation unavailable. Check local configuration and Pi login.",
      },
      400,
    ),
  );
  app.use("/api/*", async (_c, next) => {
    factories = await loadFactories();
    await next();
  });
  const find = (id: string) => {
    const f = factories.find((f) => f.id === id);
    if (!f) throw Error("Unknown factory");
    return f;
  };
  app.get("/api/models", async (c) => c.json(await catalog()));
  app.get("/api/agent-settings", async (c) => {
    const id = c.req.query("factoryId");
    if (id) find(id);
    const stored = await settings.read();
    const effective = await settings.effective(id || "");
    return c.json({
      ...stored,
      ...effective,
      path: settings.path,
      scope: id || null,
    });
  });
  app.put("/api/agent-settings", async (c) => {
    const body = z
      .object({
        factoryId: z.string().nullable(),
        config: agentConfigSchema.nullable(),
        revision: z.string(),
      })
      .strict()
      .parse(await c.req.json());
    if (body.factoryId) find(body.factoryId);
    if (body.config?.model) {
      const model = (await catalog()).find(
        (m) =>
          m.provider === body.config!.model!.provider &&
          m.id === body.config!.model!.id,
      );
      if (!model)
        throw new SettingsError(
          "Selected model is not available through current Pi credentials.",
        );
      if (!model.thinking.includes(body.config.thinking))
        throw new SettingsError(
          "Reasoning effort is not supported by this model.",
        );
    }
    return c.json(
      await settings.save(body.factoryId, body.config, body.revision),
    );
  });
  const direct = process.env.MILLWRIGHT_READ_ONLY !== "1";
  const legacyStore = cronStore();
  if (!direct) legacyStore.canApply = false;
  const changes = new ScheduleChanges(legacyStore, async (id) => {
    const f = (await loadFactories()).find((f) => f.id === id);
    if (!f) throw Error("Factory removed");
    return f;
  });
  const control = new FactoryControl(async (id) => {
    const f = (await loadFactories()).find((f) => f.id === id);
    if (!f) throw Error("Factory removed");
    return f;
  }, cronStore(direct));
  const controlFor = (id: string): WriteControl | undefined =>
    direct
      ? {
          writeSource: (e, h, c, s) => control.writeSource(id, e, h, c, s),
          patchSource: (e, h, o, n, s) =>
            control.patchSource(id, e, h, o, n, s),
          readCron: () => control.readCron(id),
          setSchedule: (w, s, h, r) => control.setSchedule(id, w, s, h, r),
          history: () => control.list(id),
          ...(find(id).workspace === join(workspaceRoot(), id)
            ? {
                createWorker: async (
                  input: import("../../packages/factory/workspace-worker.ts").NewWorker,
                ) => {
                  const current = (await loadFactories()).find(
                    (f) => f.id === id,
                  );
                  if (!current) throw Error("Factory removed");
                  return createOwnedWorker(current, input);
                },
              }
            : {}),
        }
      : undefined;
  app.post("/api/factories", async (c) => {
    if (!direct) return c.json({ error: "Read-only mode" }, 403);
    const input = z
      .object({
        id: z
          .string()
          .regex(/^[a-z0-9-]+$/)
          .max(64),
        name: z.string().min(1).max(100),
      })
      .parse(await c.req.json());
    if (factories.some((f) => f.id === input.id))
      return c.json({ error: "Factory ID already exists" }, 409);
    return c.json(await createWorkspace(input.id, input.name), 201);
  });
  app.get("/api/factories/:id/changes", async (c) =>
    c.json({
      mode: direct ? "direct" : "read-only",
      changes: await control.list(find(c.req.param("id")).id),
    }),
  );
  app.get("/api/factories/:id/changes/:changeId", async (c) =>
    c.json(
      await control.diff(find(c.req.param("id")).id, c.req.param("changeId")),
    ),
  );
  const adapter = (id: string) =>
    localAdapter(
      async () => find(id),
      (workerId, schedule) => changes.propose(id, workerId, schedule),
      controlFor(id),
    );
  app.get("/api/factories/:id/execution", async (c) =>
    c.json(await adapter(c.req.param("id")).execution()),
  );
  app.get("/api/factories/:id/execution/:workerId/logs/:name", async (c) =>
    c.json(
      await adapter(c.req.param("id")).executionLog(
        c.req.param("workerId"),
        c.req.param("name"),
      ),
    ),
  );
  app.post("/api/factories/:id/execution/:workerId/dispatch", async (c) => {
    const id = c.req.param("id");
    const { config } = await settings.effective(id);
    if (!direct || config.writeMode !== "direct")
      return c.json(
        { error: "Inspection mode: dispatch changes are disabled" },
        403,
      );
    const body = z
      .object({ paused: z.boolean(), revision: z.string().length(64) })
      .strict()
      .parse(await c.req.json());
    try {
      return c.json(
        await adapter(id).setDispatch!(
          c.req.param("workerId"),
          body.paused,
          body.revision,
        ),
      );
    } catch (e) {
      return c.json(
        {
          error: (e as Error).message.includes("changed")
            ? "Dispatch state changed. Refresh and retry."
            : "Dispatch update unavailable. Check the execution profile and refresh.",
        },
        409,
      );
    }
  });
  app.get("/api/factories/:id/proposals", (c) =>
    c.json(changes.list(find(c.req.param("id")).id)),
  );
  app.post("/api/factories/:id/proposals", async (c) => {
    const body = z
      .object({ workerId: z.string(), schedule: z.string().max(100) })
      .parse(await c.req.json());
    return c.json(
      await changes.propose(
        find(c.req.param("id")).id,
        body.workerId,
        body.schedule,
      ),
    );
  });
  app.post("/api/proposals/:id/approve", async (c) => {
    if (
      c.req.header("x-millwright-approval") !== "confirm-schedule" ||
      c.req.header("origin") !== "http://" + c.req.header("host")
    )
      return c.json(
        { error: "Explicit same-origin UI approval required" },
        403,
      );
    return c.json(await changes.approve(c.req.param("id")));
  });
  app.post("/api/proposals/:id/reject", (c) =>
    c.json(changes.reject(c.req.param("id"))),
  );
  app.get("/api/factories", (c) =>
    c.json(factories.map(({ id, name, hostId }) => ({ id, name, hostId }))),
  );
  app.get("/api/factories/:id", async (c) => {
    const local = adapter(c.req.param("id"));
    const { config } = await settings.effective(c.req.param("id"));
    const writable = config.writeMode === "direct" && direct;
    return c.json({
      ...(await local.describe()),
      capabilities: {
        ...local.capabilities,
        writeSources: writable,
        directSchedules: writable,
        pauseResume: writable,
        createWorkers: writable && local.capabilities.createWorkers,
      },
      agent: config,
    });
  });
  app.get("/api/factories/:id/observations", async (c) =>
    c.json(await adapter(c.req.param("id")).observe()),
  );
  app.get("/api/factories/:id/evidence/:evidence", async (c) =>
    c.json(await adapter(c.req.param("id")).evidence(c.req.param("evidence"))),
  );
  app.post("/api/factories/:id/conversations", async (c) => {
    const factory = find(c.req.param("id"));
    for (const [id, v] of conversations)
      if (!v.busy && Date.now() - v.lastUsed > 1800000) {
        v.session.dispose();
        conversations.delete(id);
      }
    if (conversations.size >= 8)
      return c.json(
        {
          error: "Conversation limit reached. Reset an existing conversation.",
        },
        429,
      );
    const { config } = await settings.effective(factory.id);
    if (!config.model)
      throw new SettingsError(
        "Choose a control-plane model in Settings before starting a chat.",
      );
    const { session, model, beginTurn, workingDirectory, tools } =
      await newSession(
        factory,
        undefined,
        config.writeMode === "direct" ? controlFor(factory.id) : undefined,
        config,
      );
    const id = crypto.randomUUID();
    conversations.set(id, {
      session,
      model,
      config,
      beginTurn,
      factoryId: factory.id,
      busy: false,
      lastUsed: Date.now(),
    });
    return c.json({ id, model, config, workingDirectory, tools });
  });
  app.post("/api/conversations/:id/messages", async (c) => {
    const v = conversations.get(c.req.param("id"));
    if (!v)
      return c.json({ error: "Conversation expired; start a new chat." }, 404);
    if (v.busy) return c.json({ error: "Conversation is busy" }, 409);
    const body = await c.req.json();
    const messages = z
      .array(
        z.object({
          role: z.string(),
          parts: z.array(
            z
              .object({ type: z.string(), text: z.string().optional() })
              .passthrough(),
          ),
        }),
      )
      .parse(body.messages);
    const last = messages.at(-1);
    if (last?.role !== "user")
      return c.json({ error: "Expected a user message" }, 400);
    const text = last.parts
      .filter((p) => p.type === "text")
      .map((p) => p.text || "")
      .join("\n");
    if (!text.trim() || text.length > 8000)
      return c.json({ error: "Message must be 1–8000 characters" }, 400);
    if (v.session.messages.length > 100)
      return c.json({ error: "Conversation budget reached; reset chat." }, 429);
    v.beginTurn?.();
    v.busy = true;
    v.lastUsed = Date.now();
    const stream = createUIMessageStream({
      execute: async ({ writer }) => {
        let calls = 0,
          chars = 0;
        const id = crypto.randomUUID();
        writer.write({ type: "start", messageId: id });
        writer.write({ type: "text-start", id });
        const abort = () => {
          void v.session.abort();
        };
        c.req.raw.signal.addEventListener("abort", abort);
        const timer = setTimeout(abort, v.config.maxSeconds * 1000);
        const unsub = v.session.subscribe((e) => {
          if (
            e.type === "message_update" &&
            e.assistantMessageEvent.type === "text_delta"
          ) {
            const delta = e.assistantMessageEvent.delta;
            chars += delta.length;
            if (chars > v.config.maxOutputChars) {
              abort();
              return;
            }
            writer.write({ type: "text-delta", id, delta });
          }
          if (e.type === "tool_execution_end") {
            writer.write({
              type: "data-activity",
              data: {
                id: e.toolCallId,
                tool: e.toolName,
                state: e.isError ? "failed" : "finished",
              },
              transient: true,
            });
          }
          if (e.type === "tool_execution_start") {
            calls++;
            writer.write({
              type: "data-activity",
              data: { id: e.toolCallId, tool: e.toolName, state: "running" },
              transient: true,
            });
            if (calls > v.config.maxToolCalls) abort();
          }
        });
        try {
          await v.session.prompt(text);
          const last = v.session.messages.at(-1);
          if (last?.role === "assistant" && last.stopReason === "error")
            throw Error("Provider error");
        } catch {
          writer.write({
            type: "error",
            errorText:
              "Agent request stopped or failed. Some changes may already have completed: inspect Changes before retrying. Check Pi login if no tools ran.",
          });
        } finally {
          clearTimeout(timer);
          c.req.raw.signal.removeEventListener("abort", abort);
          unsub();
          v.busy = false;
          v.lastUsed = Date.now();
          writer.write({ type: "text-end", id });
          writer.write({ type: "finish" });
        }
      },
      onError: () =>
        "Chat stream unavailable. Inspect Changes before retrying; completed writes are not undone.",
    });
    return createUIMessageStreamResponse({ stream });
  });
  app.post("/api/conversations/:id/abort", async (c) => {
    await conversations.get(c.req.param("id"))?.session.abort();
    return c.json({ ok: true });
  });
  app.delete("/api/conversations/:id", (c) => {
    conversations.get(c.req.param("id"))?.session.dispose();
    conversations.delete(c.req.param("id"));
    return c.json({ ok: true });
  });
  return app;
}
