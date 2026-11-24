import { describe as suite, it, expect, afterEach, vi } from "vitest";
import {
  mkdtemp,
  writeFile,
  mkdir,
  rm,
  symlink,
  unlink,
} from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import {
  observe,
  evidence,
  workers,
  loadFactories,
  boundedFile,
  describe,
  type Factory,
} from "./index.ts";
const roots: string[] = [];
async function fixture() {
  const root = await mkdtemp(join(tmpdir(), "mw-"));
  roots.push(root);
  vi.stubEnv("MILLWRIGHT_WORKSPACES", join(root, "workspaces"));
  const f: Factory = {
    id: "test",
    name: "Test",
    hostId: "local",
    connections: [],
    workers: ["fetch", "summarize"].map((id) => ({
      id,
      name: id,
      purpose: "Registered task",
      script: join(root, id + ".sh"),
      skills: [
        {
          id: "instructions",
          name: "Instructions",
          path: join(root, id + ".md"),
        },
      ],
      state: join(root, id),
      pausePaths: [join(root, "pause")],
      flags: [],
      servicePatterns: ["test-agent-*"],
    })),
  };
  for (const w of workers(f)) {
    await mkdir(join(w.state!, "queue"), { recursive: true });
    await writeFile(w.script, "script");
    await writeFile(w.skills[0].path, "instructions");
  }
  return { root, f };
}
afterEach(async () => {
  vi.unstubAllEnvs();
  await Promise.all(
    roots.splice(0).map((p) => rm(p, { recursive: true, force: true })),
  );
});
suite("registered factory observation", () => {
  it("preserves partial results and unknown schedule when host commands fail", async () => {
    const { f } = await fixture();
    const o = await observe(f, async () => {
      throw Error();
    });
    expect(o.errors).toHaveLength(2);
    expect(o.services).toBeNull();
    expect(o.workers[0].status).toBe("unknown");
    expect(o.workers[0].scriptStatus).toBe("available");
  });
  it("reads schedules and registered pause paths", async () => {
    const { f, root } = await fixture();
    await writeFile(join(root, "pause"), "");
    await writeFile(join(f.workers[0].state!, "queue/1.json"), "{}");
    const o = await observe(f, async (cmd) =>
      cmd === "crontab" ? "*/5 * * * * " + f.workers[0].script : "",
    );
    expect(o.workers[0].queueEntries).toBe(1);
    expect(o.workers[0].schedule).toEqual(["*/5 * * * *"]);
    expect(o.workers[1].paused).toBe(true);
    expect(o.services).toEqual([]);
  });
  it("marks a deleted script unavailable instead of healthy", async () => {
    const { f } = await fixture();
    await unlink(f.workers[0].script);
    const o = await observe(f, async () => "");
    expect(o.workers).toHaveLength(2);
    expect(o.workers[0].scriptStatus).toBe("missing");
    expect(o.workers[0].status).toBe("unavailable");
  });
  it("marks a deleted skill unavailable and rejects its evidence", async () => {
    const { f } = await fixture();
    await unlink(f.workers[0].skills[0].path);
    const o = await observe(f, async () => "");
    expect(o.workers[0].skills[0].status).toBe("missing");
    expect(o.workers[0].status).toBe("unavailable");
    await expect(evidence(f, "fetch:skill:instructions")).rejects.toThrow();
  });
  it("adds and removes arbitrary worker registrations", async () => {
    const { f } = await fixture();
    f.workers.push({ ...f.workers[0], id: "email", name: "Email" });
    expect((await observe(f, async () => "")).workers.map((w) => w.id)).toEqual(
      ["fetch", "summarize", "email"],
    );
    f.workers.splice(0, 1);
    expect(describe(f).workers.map((w) => w.id)).toEqual([
      "summarize",
      "email",
    ]);
    await expect(evidence(f, "fetch:script")).rejects.toThrow("Unknown");
  });
  it("supports no workers without listing all host services", async () => {
    const { f } = await fixture();
    f.workers = [];
    const commands: string[] = [];
    const o = await observe(f, async (cmd) => {
      commands.push(cmd);
      return "";
    });
    expect(o.workers).toEqual([]);
    expect(commands).toEqual(["crontab"]);
  });
  it("allows multiple skills and only registered evidence IDs", async () => {
    const { f } = await fixture();
    f.workers[0].skills.push({ ...f.workers[0].skills[0], id: "secondary" });
    expect(describe(f).evidenceSources).toHaveLength(5);
    const e = await evidence(f, "fetch:skill:secondary");
    expect(e.excerpt).toBe("instructions");
    expect(e.fingerprint).toHaveLength(64);
    await expect(evidence(f, "../../secret")).rejects.toThrow();
  });
  it("ignores cron comments and another command that mentions the script", async () => {
    const { f } = await fixture();
    const o = await observe(f, async (cmd) =>
      cmd === "crontab"
        ? "# */5 * * * * " +
          f.workers[0].script +
          "\n* * * * * echo " +
          f.workers[0].script
        : "",
    );
    expect(o.workers[0].schedule).toEqual([]);
    expect(o.workers[0].status).toBe("unscheduled");
  });
  it("rejects symlinked and oversized sources", async () => {
    const { root } = await fixture();
    await writeFile(join(root, "secret"), "private");
    await symlink(join(root, "secret"), join(root, "link"));
    await expect(boundedFile(join(root, "link"))).rejects.toThrow();
    await expect(boundedFile(join(root, "secret"), 2)).rejects.toThrow();
  });
  it("rejects duplicate factory, worker and skill IDs", async () => {
    const { root, f } = await fixture();
    const path = join(root, "config");
    await writeFile(path, JSON.stringify([f, f]));
    await expect(loadFactories(path)).rejects.toThrow("Duplicate factory");
    f.workers.push(f.workers[0]);
    await writeFile(path, JSON.stringify([f]));
    await expect(loadFactories(path)).rejects.toThrow("Duplicate worker");
    f.workers.pop();
    f.workers[0].skills.push(f.workers[0].skills[0]);
    await writeFile(path, JSON.stringify([f]));
    await expect(loadFactories(path)).rejects.toThrow("Duplicate component");
  });
  it("loads edited registrations afresh and permits an empty inventory", async () => {
    const { root, f } = await fixture();
    const path = join(root, "config");
    await writeFile(path, JSON.stringify([f]));
    expect((await loadFactories(path))[0].workers).toHaveLength(2);
    f.workers = [];
    await writeFile(path, JSON.stringify([f]));
    expect((await loadFactories(path))[0].workers).toEqual([]);
    await writeFile(path, "[]");
    expect(await loadFactories(path)).toEqual([]);
  });
});
