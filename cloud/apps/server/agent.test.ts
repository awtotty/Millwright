import { it, expect, vi, afterEach } from "vitest";
import { mkdtemp, rm } from "node:fs/promises";
import { join } from "node:path";
import { tmpdir } from "node:os";
import { defaultConfig } from "./settings";
import type { Factory } from "../../packages/factory/index";
const captured = vi.hoisted(() => ({ options: null as any }));
vi.mock("./models", () => ({
  createModelRuntime: async () => ({}),
  selectModel: async () => ({ provider: "test", id: "small" }),
}));
vi.mock("@earendil-works/pi-coding-agent", async () => {
  const actual = await vi.importActual<any>("@earendil-works/pi-coding-agent");
  return {
    ...actual,
    createAgentSession: async (options: any) => {
      captured.options = options;
      return {
        session: { getActiveToolNames: () => options.tools, dispose: () => {} },
      };
    },
  };
});
import { newSession } from "./agent";
const roots: string[] = [];
afterEach(async () => {
  await Promise.all(
    roots.splice(0).map((p) => rm(p, { recursive: true, force: true })),
  );
});
const f: Factory = {
  id: "test",
  name: "Test",
  hostId: "local",
  workers: [],
  connections: [],
};
it("wires full Pi tools into the selected factory directory, not the Millwright cwd", async () => {
  const root = await mkdtemp(join(tmpdir(), "mw-agent-"));
  roots.push(root);
  const result = await newSession(
    { ...f, workingDirectory: root },
    undefined,
    undefined,
    { ...defaultConfig, model: { provider: "test", id: "small" } },
  );
  expect(captured.options.cwd).toBe(root);
  expect(result.tools).toContain("factory_bash");
  expect(result.tools).toContain("factory_read");
  expect(result.tools).toContain("factory_write");
  expect(captured.options.resourceLoader.getSystemPrompt()).toContain(
    "not an OS sandbox",
  );
  expect(captured.options.resourceLoader.getExtensions().extensions).toEqual(
    [],
  );
});
it("never gives inspection sessions general shell or file tools", async () => {
  const result = await newSession(f, undefined, undefined, {
    ...defaultConfig,
    model: { provider: "test", id: "small" },
    writeMode: "inspect",
  });
  expect(result.tools).toEqual([
    "describeFactory",
    "observeFactory",
    "readFactoryEvidence",
    "inspectFactoryExecution",
    "readFactoryLog",
  ]);
  expect(result.tools).not.toContain("setFactoryDispatch");
  expect(captured.options.customTools.map((t: any) => t.name)).not.toContain(
    "factory_bash",
  );
});
