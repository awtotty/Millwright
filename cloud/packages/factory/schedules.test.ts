import { it, expect, vi } from "vitest";
import { mkdtemp, writeFile, readFile, rm } from "node:fs/promises";
import { join } from "node:path";
import { tmpdir } from "node:os";
import {
  ScheduleChanges,
  replaceSchedule,
  validateSchedule,
  cronStore,
  type CronStore,
} from "./schedules";
import type { Factory } from "./index";
const factory: Factory = {
  id: "f",
  name: "Test",
  hostId: "local",
  connections: [],
  workers: [
    {
      id: "w",
      name: "Worker",
      purpose: "Test",
      script: "/test/worker",
      skills: [],
      pausePaths: [],
      flags: [],
      servicePatterns: [],
    },
  ],
};
const before =
  "# other\n*/5 * * * * /test/worker >> /tmp/log 2>&1 # retain\n0 1 * * * /another\n";
function setup() {
  let text = before;
  const write = vi.fn(async (value: string) => {
    text = value;
  });
  const store: CronStore = {
    label: "test",
    canApply: true,
    read: async () => text,
    write,
  };
  const changes = new ScheduleChanges(store, async () => factory);
  return {
    changes,
    write,
    change: (value: string) => {
      text = value;
    },
    store,
  };
}
it("only replaces the five cron fields and preserves all unrelated bytes", () => {
  const r = replaceSchedule(before, "/test/worker", "*/10 * * * *");
  expect(r.after).toBe(before.replace("*/5", "*/10"));
});
it("rejects injections, macros, invalid ranges, and ambiguous or missing entries", () => {
  for (const s of [
    "* * * * *\n/bin/evil",
    "@hourly",
    "60 * * * *",
    "*/0 * * * *",
    "* * 0 * *",
    "* * * * MON",
    "1-0 * * * *",
  ])
    expect(() => validateSchedule(s)).toThrow();
  expect(() =>
    replaceSchedule(before + before, "/test/worker", "*/10 * * * *"),
  ).toThrow();
  expect(() => replaceSchedule(before, "/unknown", "*/10 * * * *")).toThrow();
});
it("proposal alone never writes; approval applies once and verifies", async () => {
  const { changes, write } = setup();
  const p = await changes.propose("f", "w", "*/10 * * * *");
  expect(write).not.toHaveBeenCalled();
  expect((await changes.approve(p.id)).status).toBe("applied");
  expect(write).toHaveBeenCalledTimes(1);
  await expect(changes.approve(p.id)).rejects.toThrow();
});
it("rejects stale crontab without writing", async () => {
  const { changes, write, change } = setup();
  const p = await changes.propose("f", "w", "*/10 * * * *");
  change(before + "# human edit\n");
  expect((await changes.approve(p.id)).status).toBe("failed");
  expect(write).not.toHaveBeenCalled();
});
it("rejects changed registration without writing", async () => {
  const { store, write } = setup();
  let current = factory;
  const changes = new ScheduleChanges(store, async () => current);
  const p = await changes.propose("f", "w", "*/10 * * * *");
  current = { ...factory, name: "changed" };
  expect((await changes.approve(p.id)).status).toBe("failed");
  expect(write).not.toHaveBeenCalled();
});
it("cannot approve rejected or expired proposals", async () => {
  const { changes, write } = setup();
  const p = await changes.propose("f", "w", "*/10 * * * *");
  changes.reject(p.id);
  await expect(changes.approve(p.id)).rejects.toThrow();
  const p2 = await changes.propose("f", "w", "*/15 * * * *");
  const now = vi.spyOn(Date, "now").mockReturnValue(Date.now() + 700000);
  try {
    await expect(changes.approve(p2.id)).rejects.toThrow("expired");
    expect(write).not.toHaveBeenCalled();
  } finally {
    now.mockRestore();
  }
});
it("disabled application never writes", async () => {
  const { store, write } = setup();
  store.canApply = false;
  const changes = new ScheduleChanges(store, async () => factory);
  const p = await changes.propose("f", "w", "*/10 * * * *");
  await expect(changes.approve(p.id)).rejects.toThrow("disabled");
  expect(write).not.toHaveBeenCalled();
});
it("failed verification is not reported as applied or retried", async () => {
  const { store } = setup();
  store.write = async () => {};
  const changes = new ScheduleChanges(store, async () => factory);
  const p = await changes.propose("f", "w", "*/10 * * * *");
  expect((await changes.approve(p.id)).status).toBe("failed");
  await expect(changes.approve(p.id)).rejects.toThrow();
});
it("uses a disposable file for end-to-end installation", async () => {
  const root = await mkdtemp(join(tmpdir(), "mw-cron-"));
  const previous = process.env.MILLWRIGHT_CRONTAB_FILE;
  try {
    const path = join(root, "crontab");
    await writeFile(path, before);
    process.env.MILLWRIGHT_CRONTAB_FILE = path;
    const changes = new ScheduleChanges(cronStore(), async () => factory);
    const p = await changes.propose("f", "w", "*/10 * * * *");
    expect(await readFile(path, "utf8")).toBe(before);
    expect((await changes.approve(p.id)).status).toBe("applied");
    expect(await readFile(path, "utf8")).toBe(before.replace("*/5", "*/10"));
  } finally {
    if (previous === undefined) delete process.env.MILLWRIGHT_CRONTAB_FILE;
    else process.env.MILLWRIGHT_CRONTAB_FILE = previous;
    await rm(root, { recursive: true, force: true });
  }
});
