import { it, expect, afterEach } from "vitest";
import {
  mkdtemp,
  writeFile,
  readFile,
  mkdir,
  readdir,
  stat,
  rm,
  symlink,
} from "node:fs/promises";
import { join } from "node:path";
import { tmpdir } from "node:os";
import { FactoryControl, fingerprint } from "./control";
import type { Factory } from "./index";
const roots: string[] = [];
afterEach(async () => {
  await Promise.all(
    roots.splice(0).map((p) => rm(p, { recursive: true, force: true })),
  );
});
async function fixture() {
  const root = await mkdtemp(join(tmpdir(), "mw-control-"));
  roots.push(root);
  const script = join(root, "worker.sh");
  await writeFile(script, "#!/bin/sh\necho hello\n", { mode: 0o750 });
  let text =
    "*/5 * * * * " + script + " # preserve\n0 1 * * * /other/factory\n";
  let current: Factory = {
    id: "f",
    name: "Factory",
    hostId: "local",
    connections: [],
    workers: [
      {
        id: "worker",
        name: "Worker",
        purpose: "Test",
        script,
        skills: [],
        pausePaths: [],
        flags: [],
        servicePatterns: [],
      },
    ],
  };
  const dir = join(root, "changes");
  const control = new FactoryControl(
    async (id) => {
      if (id !== "f") throw Error("Unknown factory");
      return current;
    },
    {
      label: "Test cron",
      canApply: true,
      read: async () => text,
      write: async (next) => {
        text = next;
      },
    },
    dir,
  );
  return {
    root,
    script,
    control,
    dir,
    source: () => readFile(script, "utf8"),
    cron: () => text,
    setCron: (s: string) => {
      text = s;
    },
    factory: current,
    setFactory: (f: Factory) => {
      current = f;
    },
  };
}
it("writes source atomically, preserves mode, and stores private recovery evidence", async () => {
  const f = await fixture();
  const before = await f.source();
  const receipt = await f.control.writeSource(
    "f",
    "worker:script",
    fingerprint(before),
    "#!/bin/sh\necho changed\n",
    "Change greeting",
  );
  expect(receipt.status).toBe("applied");
  expect((await stat(f.script)).mode & 0o777).toBe(0o750);
  expect(await readFile(join(f.dir, receipt.id + ".before"), "utf8")).toBe(
    before,
  );
  expect((await stat(join(f.dir, receipt.id + ".before"))).mode & 0o777).toBe(
    0o600,
  );
  expect((await f.control.list("f"))[0].afterHash).toBe(
    fingerprint(await f.source()),
  );
});
it("rejects stale fingerprints without overwriting", async () => {
  const f = await fixture();
  await expect(
    f.control.writeSource("f", "worker:script", "stale", "new", "Edit"),
  ).rejects.toThrow("changed");
  expect(await f.source()).toContain("hello");
});
it("rejects unregistered sources, other factories, NUL and oversized writes", async () => {
  const f = await fixture();
  await expect(
    f.control.writeSource("f", "../../auth", "x", "new", "Edit"),
  ).rejects.toThrow();
  await expect(
    f.control.writeSource("other", "worker:script", "x", "new", "Edit"),
  ).rejects.toThrow();
  await expect(
    f.control.writeSource("f", "worker:script", "x", "a".repeat(64001), "Edit"),
  ).rejects.toThrow();
  await expect(
    f.control.writeSource("f", "worker:script", "x", "\0", "Edit"),
  ).rejects.toThrow();
});
it("targeted edits require one exact region and preserve surrounding bytes", async () => {
  const f = await fixture();
  const before = await f.source();
  expect(
    (
      await f.control.patchSource(
        "f",
        "worker:script",
        fingerprint(before),
        "hello",
        "world",
        "Greeting",
      )
    ).status,
  ).toBe("applied");
  expect(await f.source()).toBe(before.replace("hello", "world"));
  await expect(
    f.control.patchSource(
      "f",
      "worker:script",
      fingerprint(await f.source()),
      "",
      "new",
      "Edit",
    ),
  ).rejects.toThrow();
});
it("does not follow source symlinks", async () => {
  const f = await fixture();
  const link = join(f.root, "link");
  await symlink(f.script, link);
  f.factory.workers[0].script = link;
  await expect(
    f.control.writeSource(
      "f",
      "worker:script",
      fingerprint(await f.source()),
      "new",
      "Edit",
    ),
  ).rejects.toThrow("Symlink");
});
it("updates, removes, and creates only registered worker cron entries", async () => {
  const f = await fixture();
  const other = "0 1 * * * /other/factory\n";
  let snapshot = await f.control.readCron("f");
  expect(snapshot.entries).toHaveLength(1);
  expect(snapshot.entries[0].lines[0]).not.toContain("/other/factory");
  expect(
    (
      await f.control.setSchedule(
        "f",
        "worker",
        "*/10 * * * *",
        snapshot.fingerprint,
        "Slow polling",
      )
    ).status,
  ).toBe("applied");
  expect(f.cron()).toContain("# preserve");
  expect(f.cron()).toContain(other);
  snapshot = await f.control.readCron("f");
  await f.control.setSchedule(
    "f",
    "worker",
    null,
    snapshot.fingerprint,
    "Unschedule",
  );
  expect(f.cron()).toBe(other);
  snapshot = await f.control.readCron("f");
  await f.control.setSchedule(
    "f",
    "worker",
    "*/15 * * * *",
    snapshot.fingerprint,
    "Reschedule",
  );
  expect(f.cron()).toContain(other);
  expect(f.cron()).toContain("*/15 * * * * " + f.script);
});
it("rejects cron conflicts and command injection", async () => {
  const f = await fixture();
  const s = await f.control.readCron("f");
  f.setCron(f.cron() + "# human edit\n");
  await expect(
    f.control.setSchedule("f", "worker", "*/10 * * * *", s.fingerprint, "Edit"),
  ).rejects.toThrow("changed");
  const latest = await f.control.readCron("f");
  await expect(
    f.control.setSchedule(
      "f",
      "worker",
      "* * * * * evil",
      latest.fingerprint,
      "Edit",
    ),
  ).rejects.toThrow();
});
it("serializes conflicting writes so one wins and the other must re-read", async () => {
  const f = await fixture();
  const before = await f.source();
  const results = await Promise.allSettled(
    ["one", "two"].map((s) =>
      f.control.writeSource(
        "f",
        "worker:script",
        fingerprint(before),
        s,
        "Edit",
      ),
    ),
  );
  expect(results.filter((r) => r.status === "fulfilled")).toHaveLength(1);
  expect(results.filter((r) => r.status === "rejected")).toHaveLength(1);
});
it("shows only this worker cron lines in before/after history", async () => {
  const f = await fixture();
  const snapshot = await f.control.readCron("f");
  const receipt = await f.control.setSchedule(
    "f",
    "worker",
    "*/10 * * * *",
    snapshot.fingerprint,
    "Polling",
  );
  const diff = await f.control.diff("f", receipt.id);
  expect(diff.before).not.toContain("/other/factory");
  expect(diff.after).toContain("*/10");
  await expect(f.control.diff("other", receipt.id)).rejects.toThrow();
});
it("retains source snapshots and never executes edited content", async () => {
  const f = await fixture();
  const before = await f.source();
  const receipt = await f.control.writeSource(
    "f",
    "worker:script",
    fingerprint(before),
    "this is intentionally not executable syntax",
    "Test edit",
  );
  expect((await f.control.diff("f", receipt.id)).before).toBe(before);
  expect((await f.control.diff("f", receipt.id)).after).toContain(
    "intentionally",
  );
});
it("refuses an insecure recovery directory before touching source", async () => {
  const f = await fixture();
  await mkdir(f.dir, { mode: 0o755 });
  const before = await f.source();
  await expect(
    f.control.writeSource(
      "f",
      "worker:script",
      fingerprint(before),
      "new",
      "Edit",
    ),
  ).rejects.toThrow("private");
  expect(await f.source()).toBe(before);
});
