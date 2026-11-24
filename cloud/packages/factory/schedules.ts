import { readFile, writeFile, realpath, stat } from "node:fs/promises";
import { execFile } from "node:child_process";
import { promisify } from "node:util";
import { createHash, randomUUID } from "node:crypto";
import {
  workers,
  type Factory,
  expand,
  scriptCommands,
  evidenceSources,
} from "./index.ts";
import { sourceTarget } from "./sources.ts";
const exec = promisify(execFile);
export function validateSchedule(value: string) {
  const fields = value.trim().split(/\s+/);
  const maxima = [59, 23, 31, 12, 7],
    minima = [0, 0, 1, 1, 0];
  if (fields.length !== 5) throw Error("Use five numeric cron fields");
  fields.forEach((field, i) => {
    for (const part of field.split(",")) {
      const match = /^(\*|\d+(?:-\d+)?)(?:\/(\d+))?$/.exec(part);
      if (!match) throw Error("Unsupported cron expression");
      if (match[2] && (+match[2] < 1 || +match[2] > maxima[i] + 1))
        throw Error("Invalid cron step");
      if (match[1] !== "*") {
        const range = match[1].split("-").map(Number);
        if (
          range.some((n) => n < minima[i] || n > maxima[i]) ||
          (range.length === 2 && range[0] > range[1])
        )
          throw Error("Cron value outside range");
      }
    }
  });
  return fields.join(" ");
}
export function replaceSchedule(
  before: string,
  script: string,
  schedule: string,
) {
  const valid = validateSchedule(schedule);
  const lines = before.split("\n");
  const found = lines
    .map((line, index) => ({
      line,
      index,
      match: /^(\s*)(\S+\s+\S+\s+\S+\s+\S+\s+\S+)(\s+)(\S+)(.*)$/.exec(line),
    }))
    .filter((x) => !x.line.trim().startsWith("#") && x.match?.[4] === script);
  if (found.length !== 1)
    throw Error("Expected exactly one direct cron entry for this script");
  const item = found[0];
  validateSchedule(item.match![2]);
  const replacement =
    item.match![1] + valid + item.match![3] + item.match![4] + item.match![5];
  if (replacement === item.line) throw Error("Schedule is already set");
  lines[item.index] = replacement;
  return { after: lines.join("\n"), oldLine: item.line, newLine: replacement };
}
export type CronStore = {
  label: string;
  canApply: boolean;
  read: () => Promise<string>;
  write: (text: string) => Promise<void>;
};
export function cronStore(directControl = false): CronStore {
  const file = process.env.MILLWRIGHT_CRONTAB_FILE;
  if (file) {
    const path = expand(file);
    const check = async () => {
      if ((await realpath(path)) !== path || !(await stat(path)).isFile())
        throw Error("Disposable crontab must be an existing non-symlink file");
    };
    return {
      label: "Disposable crontab file",
      canApply: true,
      read: async () => {
        await check();
        const s = await stat(path);
        if (s.size > 128000) throw Error("Crontab too large");
        return readFile(path, "utf8");
      },
      write: async (text) => {
        await check();
        await writeFile(path, text);
      },
    };
  }
  return {
    label: "Live user crontab",
    canApply:
      directControl || process.env.MILLWRIGHT_ENABLE_LIVE_SCHEDULES === "1",
    read: async () =>
      (await exec("crontab", ["-l"], { timeout: 5000, maxBuffer: 128000 }))
        .stdout,
    write: async (text) => {
      if (
        !directControl &&
        process.env.MILLWRIGHT_ENABLE_LIVE_SCHEDULES !== "1"
      )
        throw Error("Live writes are disabled");
      await new Promise<void>((resolve, reject) => {
        const child = execFile(
          "crontab",
          ["-"],
          { timeout: 5000, maxBuffer: 128000 },
          (error) => (error ? reject(error) : resolve()),
        );
        child.stdin?.end(text);
      });
    },
  };
}
const hash = (s: string) => createHash("sha256").update(s).digest("hex");
export type Proposal = {
  id: string;
  factoryId: string;
  workerId: string;
  schedule: string;
  target: string;
  canApply: boolean;
  oldLine: string;
  newLine: string;
  createdAt: string;
  expiresAt: string;
  status: "pending" | "applying" | "applied" | "rejected" | "failed";
  message?: string;
};
export class ScheduleChanges {
  private entries = new Map<
    string,
    { proposal: Proposal; before: string; after: string; registration: string }
  >();
  private busy = false;
  constructor(
    private store: CronStore,
    private resolveFactory: (id: string) => Promise<Factory>,
  ) {}
  async propose(factoryId: string, workerId: string, schedule: string) {
    for (const [id, e] of this.entries)
      if (Date.parse(e.proposal.expiresAt) < Date.now())
        this.entries.delete(id);
    if (this.entries.size >= 64) throw Error("Too many proposals");
    const factory = await this.resolveFactory(factoryId);
    const worker = workers(factory).find((w) => w.id === workerId);
    if (!worker) throw Error("Unknown worker");
    const before = await this.store.read();
    if (worker.scriptSource?.mode === "linked")
      await sourceTarget(
        evidenceSources(factory).find((s) => s.id === workerId + ":script")!,
      );
    const commands = scriptCommands(worker);
    const matches = before
      .split("\n")
      .filter(
        (l) =>
          !l.trim().startsWith("#") &&
          commands.includes(l.trim().split(/\s+/)[5]),
      );
    if (matches.length !== 1)
      throw Error("Expected one registered worker cron entry");
    const change = replaceSchedule(
      before,
      matches[0].trim().split(/\s+/)[5],
      schedule,
    );
    const proposal: Proposal = {
      id: randomUUID(),
      factoryId,
      workerId,
      schedule: validateSchedule(schedule),
      target: this.store.label,
      canApply: this.store.canApply,
      oldLine: change.oldLine,
      newLine: change.newLine,
      createdAt: new Date().toISOString(),
      expiresAt: new Date(Date.now() + 600000).toISOString(),
      status: "pending",
    };
    this.entries.set(proposal.id, {
      proposal,
      before,
      after: change.after,
      registration: hash(JSON.stringify(factory)),
    });
    return { ...proposal };
  }
  list(factoryId: string) {
    return [...this.entries.values()]
      .map((e) => ({ ...e.proposal }))
      .filter((p) => p.factoryId === factoryId);
  }
  reject(id: string) {
    const e = this.entries.get(id);
    if (!e || e.proposal.status !== "pending")
      throw Error("Proposal is not pending");
    e.proposal.status = "rejected";
    return { ...e.proposal };
  }
  async approve(id: string) {
    const e = this.entries.get(id);
    if (!e || e.proposal.status !== "pending")
      throw Error("Proposal is not pending");
    if (this.busy) throw Error("Another schedule change is applying");
    if (!this.store.canApply)
      throw Error(
        "Live schedule writes are disabled; enable explicitly at startup",
      );
    if (Date.parse(e.proposal.expiresAt) < Date.now())
      throw Error("Proposal expired; request a new preview");
    this.busy = true;
    e.proposal.status = "applying";
    try {
      const current = await this.resolveFactory(e.proposal.factoryId);
      if (hash(JSON.stringify(current)) !== e.registration)
        throw Error("Factory registration changed; request a new preview");
      const source = evidenceSources(current).find(
        (s) => s.id === e.proposal.workerId + ":script",
      );
      if (source?.policy?.mode === "linked") await sourceTarget(source);
      if ((await this.store.read()) !== e.before)
        throw Error("Crontab changed; request a new preview");
      try {
        await this.store.write(e.after);
      } catch {
        throw Error(
          "Installation failed or timed out. Inspect the target before creating another proposal.",
        );
      }
      if ((await this.store.read()) !== e.after)
        throw Error("Verification failed; inspect the target before retrying");
      e.proposal.status = "applied";
      e.proposal.message = "Installed and verified by re-reading the crontab.";
    } catch (error) {
      e.proposal.status = "failed";
      e.proposal.message =
        error instanceof Error ? error.message : "Apply failed; inspect target";
    } finally {
      this.busy = false;
    }
    return { ...e.proposal };
  }
}
