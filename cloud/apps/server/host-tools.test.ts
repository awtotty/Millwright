import { it, expect, afterEach } from "vitest";
import { mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { tmpdir } from "node:os";
import { factoryHostTools, factoryDirectory } from "./host-tools";
import { toolBudget } from "./budget";
import { SessionManager } from "@earendil-works/pi-coding-agent";
import type { Factory } from "../../packages/factory/index";
const roots: string[] = [];
afterEach(async () => {
  await Promise.all(
    roots.splice(0).map((p) => rm(p, { recursive: true, force: true })),
  );
});
async function setup() {
  const root = await mkdtemp(join(tmpdir(), "mw-host-tools-"));
  roots.push(root);
  const budget = toolBudget(12);
  const tools = factoryHostTools(root).map(budget.wrap);
  const call = (name: string, params: unknown, signal?: AbortSignal) => {
    const tool = tools.find((t) => t.name === name)!;
    return tool.execute("test", params, signal, undefined, {
      cwd: root,
      hasUI: false,
      model: undefined,
      sessionManager: SessionManager.inMemory(root),
    } as any);
  };
  return { root, tools, call };
}
it("exposes standard file and shell primitives rather than only factory-specific helpers", async () => {
  const { tools } = await setup();
  expect(tools.map((t) => t.name)).toEqual([
    "factory_read",
    "factory_write",
    "factory_edit",
    "factory_bash",
    "factory_grep",
    "factory_find",
    "factory_ls",
  ]);
});
it("writes and edits files, runs a disposable job, and reads its actual log", async () => {
  const { root, call } = await setup();
  await call("factory_write", {
    path: "worker.sh",
    content: "#!/bin/sh\nprintf 'completed successfully\\n' > run.log\n",
  });
  await call("factory_edit", {
    path: "worker.sh",
    edits: [{ oldText: "completed successfully", newText: "job finished" }],
  });
  const result = await call("factory_bash", {
    command: "sh worker.sh",
    timeout: 5,
  });
  expect(JSON.stringify(result.content)).not.toContain(
    "Command exited with code",
  );
  expect(await readFile(join(root, "run.log"), "utf8")).toBe("job finished\n");
  const log = await call("factory_read", { path: "run.log" });
  expect(JSON.stringify(log.content)).toContain("job finished");
  await call("factory_bash", { command: "rm run.log", timeout: 5 });
  await expect(readFile(join(root, "run.log"))).rejects.toThrow();
});
it("checks cancellation before executing shell commands", async () => {
  const { root, call } = await setup();
  await expect(
    call(
      "factory_bash",
      { command: "touch should-not-exist" },
      AbortSignal.abort(),
    ),
  ).rejects.toThrow("cancelled");
  await expect(readFile(join(root, "should-not-exist"))).rejects.toThrow();
});
it("uses explicit factory context and rejects implicit Millwright-repo cwd", async () => {
  const { root } = await setup();
  const f: Factory = {
    id: "test",
    name: "Test",
    hostId: "local",
    workers: [],
    connections: [],
  };
  await expect(factoryDirectory(f)).rejects.toThrow("workingDirectory");
  f.workingDirectory = root;
  expect(await factoryDirectory(f)).toBe(root);
});
