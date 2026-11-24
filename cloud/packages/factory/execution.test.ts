import { it, expect, afterEach } from "vitest";
import {
  mkdtemp,
  mkdir,
  writeFile,
  readFile,
  rm,
  symlink,
} from "node:fs/promises";
import { join } from "node:path";
import { tmpdir } from "node:os";
import { executionSnapshot, setDispatch, executionLog } from "./execution";
import type { Factory } from "./index";
const roots: string[] = [];
afterEach(async () => {
  await Promise.all(
    roots.splice(0).map((p) => rm(p, { recursive: true, force: true })),
  );
});
async function setup() {
  const root = await mkdtemp(join(tmpdir(), "mw-execution-"));
  roots.push(root);
  for (const name of ["build", "repair"]) {
    await mkdir(join(root, name, "queue"), { recursive: true });
    await mkdir(join(root, name, "failed"));
  }
  const f: Factory = {
    id: "test",
    name: "Test",
    hostId: "local",
    connections: [],
    workers: ["build", "repair"].map((id) => ({
      id,
      name: id,
      purpose: "Test",
      script: join(root, id + ".sh"),
      state: join(root, id),
      skills: [],
      pausePaths: [
        join(root, id, "paused"),
        ...(id === "repair" ? [join(root, "build/paused")] : []),
      ],
      flags: [],
      servicePatterns: ["fml-build-*"],
      execution: {
        kind: "local-files",
        pausePath: join(root, id, "paused"),
        capacity: "Shared two slots",
      },
    })),
  };
  return { root, f };
}
const noServices = async () => "[]";
it("shows deliveries, historical quarantines and reported markers without inventing attempts", async () => {
  const { root, f } = await setup();
  await writeFile(
    join(root, "build/queue/FAC-1.json"),
    JSON.stringify({
      id: "FAC-1",
      readyAt: "2026-11-23",
      secret: "not returned",
    }),
  );
  await writeFile(join(root, "build/failed/FAC-2.json"), "{}");
  await writeFile(
    join(root, "build/FAC-3.done"),
    JSON.stringify({
      outcome: "completed",
      completedAt: "2026-11-23T12:00:00Z",
    }),
  );
  const result = await executionSnapshot(f, noServices);
  const w = result.workers[0] as any;
  expect(w.queue.total).toBe(1);
  expect(w.failed.total).toBe(1);
  expect(w.completed.items[0].data.outcome).toBe("completed");
  expect(JSON.stringify(result)).not.toContain("not returned");
  expect(result.limitations).toContain("trigger timestamp");
});
it("pauses and resumes only the own marker and preserves dependency pauses", async () => {
  const { root, f } = await setup();
  let result = await executionSnapshot(f, noServices);
  let own = (result.workers[0] as any).dispatch;
  await setDispatch(f, "build", true, own.revision);
  expect(await readFile(join(root, "build/paused"), "utf8")).toBe("");
  result = await executionSnapshot(f, noServices);
  const repair = (result.workers[1] as any).dispatch;
  expect(repair.effectivePaused).toBe(true);
  expect(repair.ownPaused).toBe(false);
  const resumed = await setDispatch(f, "repair", false, repair.revision);
  expect(resumed.effectivePaused).toBe(true);
  expect(resumed.message).toContain("dependency");
  own = (result.workers[0] as any).dispatch;
  expect(
    (await setDispatch(f, "build", false, own.revision)).effectivePaused,
  ).toBe(false);
});
it("rejects stale requests and unsafe pause paths", async () => {
  const { root, f } = await setup();
  const before = (await executionSnapshot(f, noServices)).workers[0] as any;
  await writeFile(join(root, "build/paused"), "");
  await expect(
    setDispatch(f, "build", false, before.dispatch.revision),
  ).rejects.toThrow("changed");
  f.workers[0].execution!.pausePath = join(root, "other");
  await expect(setDispatch(f, "build", true, "x")).rejects.toThrow(
    "registered state",
  );
});
it("reports unknown service state and shared attribution honestly", async () => {
  const { f } = await setup();
  const s = await executionSnapshot(f, async () =>
    JSON.stringify([{ unit: "fml-build-fac-1.service" }]),
  );
  expect(s.running?.[0].workerIds).toEqual(["build", "repair"]);
  expect(s.running?.[0].attribution).toContain("ambiguous");
  expect(
    (
      await executionSnapshot(f, async () => {
        throw Error();
      })
    ).running,
  ).toBeNull();
});
it("reports unsupported workers and unavailable state without zeroing failures", async () => {
  const { f, root } = await setup();
  delete f.workers[0].execution;
  f.workers[1].state = join(root, "missing");
  const s = await executionSnapshot(f, noServices);
  expect(s.workers[0].supported).toBe(false);
  expect(s.workers[1].error).toContain("unavailable");
});
it("reads bounded logs with redaction and rejects traversal/symlinks", async () => {
  const { root, f } = await setup();
  await writeFile(
    join(root, "build/worker.log"),
    "x".repeat(30000) + "\nBearer abcdef\napi_key=private\njob finished\n",
  );
  const log = await executionLog(f, "build", "worker.log");
  expect(log.truncated).toBe(true);
  expect(log.text).toContain("job finished");
  expect(log.text).not.toContain("private");
  expect(log.text).not.toContain("abcdef");
  await expect(executionLog(f, "build", "../../secret")).rejects.toThrow();
  await symlink(join(root, "build/worker.log"), join(root, "build/link.log"));
  await expect(executionLog(f, "build", "link.log")).rejects.toThrow(
    "symlinked",
  );
});
