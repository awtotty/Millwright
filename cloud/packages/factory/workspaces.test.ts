import { it, expect, afterEach } from "vitest";
import {
  mkdtemp,
  writeFile,
  readFile,
  symlink,
  unlink,
  lstat,
  rm,
  mkdir,
} from "node:fs/promises";
import { join } from "node:path";
import { tmpdir } from "node:os";
import { createWorkspace, manifests } from "./workspaces";
import { createOwnedWorker } from "./workspace-worker";
import {
  factoryListSchema,
  evidence,
  loadFactories,
  observe,
  type Factory,
} from "./index";
import { FactoryControl, fingerprint } from "./control";
const roots: string[] = [];
const previous = process.env.MILLWRIGHT_WORKSPACES;
afterEach(async () => {
  if (previous === undefined) delete process.env.MILLWRIGHT_WORKSPACES;
  else process.env.MILLWRIGHT_WORKSPACES = previous;
  await Promise.all(
    roots.splice(0).map((p) => rm(p, { recursive: true, force: true })),
  );
});
async function setup() {
  const root = await mkdtemp(join(tmpdir(), "mw-workspaces-"));
  roots.push(root);
  process.env.MILLWRIGHT_WORKSPACES = join(root, "factories");
  await createWorkspace("test", "Test");
  const factory = factoryListSchema.parse(await manifests())[0];
  const control = (f: Factory) =>
    new FactoryControl(
      async () => f,
      {
        label: "fake",
        canApply: true,
        read: async () => "",
        write: async () => {
          throw Error("No scheduling in source tests");
        },
      },
      join(root, "changes"),
    );
  return { root, factory, control };
}
it("creates a private discoverable workspace without scheduling work", async () => {
  const { factory } = await setup();
  expect(factory.workspace).toBeTruthy();
  expect(factory.workers).toEqual([]);
  expect((await lstat(factory.workspace!)).mode & 0o777).toBe(0o700);
  await expect(createWorkspace("test", "Duplicate")).rejects.toThrow();
  await expect(createWorkspace("../escape", "Bad")).rejects.toThrow();
});
it("creates owned script and skills and registers a worker without execution", async () => {
  const { factory } = await setup();
  const r = await createOwnedWorker(factory, {
    id: "worker",
    name: "Worker",
    purpose: "Test",
    script: "#!/bin/sh\necho hello\n",
    skills: [{ id: "guide", name: "Guide", content: "Instructions" }],
  });
  expect(r.scheduled).toBe(false);
  const f = factoryListSchema.parse(await manifests())[0];
  expect(f.workers).toHaveLength(1);
  expect((await evidence(f, "worker:skill:guide")).policy?.mode).toBe("owned");
  expect(
    await readFile(join(factory.workspace!, "scripts/worker.sh"), "utf8"),
  ).toContain("hello");
  await expect(
    createOwnedWorker(f, {
      id: "worker",
      name: "Duplicate",
      purpose: "Test",
      script: "no",
    }),
  ).rejects.toThrow();
});
it("rejects owned traversal and symlinked source directories", async () => {
  const { root, factory } = await setup();
  await writeFile(join(root, "outside"), "outside");
  factory.workers = [
    {
      id: "x",
      name: "X",
      purpose: "X",
      script: "../../outside",
      scriptSource: { mode: "owned" },
      skills: [],
      pausePaths: [],
      flags: [],
      servicePatterns: [],
    },
  ];
  await expect(evidence(factory, "x:script")).rejects.toThrow();
  await rm(join(factory.workspace!, "scripts"), { recursive: true });
  await symlink(root, join(factory.workspace!, "scripts"));
  await expect(
    createOwnedWorker(factory, {
      id: "worker",
      name: "X",
      purpose: "X",
      script: "no",
    }),
  ).rejects.toThrow("symlinked");
});
async function linked(access?: "read-only" | "read-write") {
  const setupData = await setup();
  const { root, factory } = setupData;
  const target = join(root, "external.md");
  await writeFile(target, "shared instructions");
  const path = join(factory.workspace!, "skills/shared.md");
  await symlink(target, path);
  factory.workers = [
    {
      id: "worker",
      name: "Worker",
      purpose: "Test",
      script: path,
      scriptSource: { mode: "linked", target, access },
      skills: [],
      pausePaths: [],
      flags: [],
      servicePatterns: [],
    },
  ];
  return { ...setupData, target, path, editor: setupData.control(factory) };
}
it("reads a pinned linked file but denies writes by default", async () => {
  const f = await linked();
  const e = await evidence(f.factory, "worker:script");
  expect(e.excerpt).toBe("shared instructions");
  expect(e.writable).toBe(false);
  await expect(
    f.editor.writeSource(
      "test",
      "worker:script",
      e.fingerprint,
      "changed",
      "Test",
    ),
  ).rejects.toThrow("read-only");
});
it("edits the approved target while preserving the workspace symlink", async () => {
  const f = await linked("read-write");
  const e = await evidence(f.factory, "worker:script");
  const receipt = await f.editor.writeSource(
    "test",
    "worker:script",
    e.fingerprint,
    "changed",
    "Update linked source",
  );
  expect(receipt.status).toBe("applied");
  expect((await lstat(f.path)).isSymbolicLink()).toBe(true);
  expect(await readFile(f.target, "utf8")).toBe("changed");
});
it("rejects retargeted symlinks even when the contents match", async () => {
  const f = await linked("read-write");
  const e = await evidence(f.factory, "worker:script");
  const other = join(f.root, "other.md");
  await writeFile(other, e.excerpt);
  await unlink(f.path);
  await symlink(other, f.path);
  await expect(evidence(f.factory, "worker:script")).rejects.toThrow(
    "target changed",
  );
  await expect(
    f.editor.writeSource(
      "test",
      "worker:script",
      e.fingerprint,
      "changed",
      "Edit",
    ),
  ).rejects.toThrow("target changed");
  expect(await readFile(other, "utf8")).toBe(e.excerpt);
});
it("observes and edits the original cron command through a workspace link", async () => {
  const f = await linked();
  let cron = "*/5 * * * * " + f.target + " # original\n";
  const o = await observe(f.factory, async (command) =>
    command === "crontab" ? cron : "",
  );
  expect(o.workers[0].schedule).toEqual(["*/5 * * * *"]);
  const editor = new FactoryControl(
    async () => f.factory,
    {
      label: "fake",
      canApply: true,
      read: async () => cron,
      write: async (text) => {
        cron = text;
      },
    },
    join(f.root, "schedule-changes"),
  );
  const snapshot = await editor.readCron("test");
  expect(snapshot.entries[0].lines).toHaveLength(1);
  expect(
    (
      await editor.setSchedule(
        "test",
        "worker",
        "*/10 * * * *",
        snapshot.fingerprint,
        "Polling",
      )
    ).status,
  ).toBe("applied");
  expect(cron).toBe("*/10 * * * * " + f.target + " # original\n");
});
it("rejects an approved target which is itself a symlink", async () => {
  const f = await linked();
  const alias = join(f.root, "alias");
  await symlink(f.target, alias);
  f.factory.workers[0].scriptSource!.target = alias;
  await expect(evidence(f.factory, "worker:script")).rejects.toThrow();
});
it("merges workspace manifests with the existing registry and rejects duplicate IDs", async () => {
  const { root } = await setup();
  const config = join(root, "registry.json");
  await writeFile(config, "[]");
  expect((await loadFactories(config))[0].id).toBe("test");
  await writeFile(
    config,
    JSON.stringify([
      {
        id: "test",
        name: "Existing",
        hostId: "local",
        workers: [],
        connections: [],
      },
    ]),
  );
  await expect(loadFactories(config)).rejects.toThrow("Duplicate");
});
