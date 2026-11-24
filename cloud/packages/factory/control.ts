import {
  mkdir,
  open,
  rename,
  unlink,
  stat,
  readFile,
  realpath,
} from "node:fs/promises";
import { join, dirname } from "node:path";
import { sourceTarget } from "./sources.ts";
import { homedir } from "node:os";
import { createHash, randomUUID } from "node:crypto";
import {
  boundedFile,
  evidenceSources,
  workers,
  scriptCommands,
  type Factory,
} from "./index.ts";
import {
  replaceSchedule,
  validateSchedule,
  type CronStore,
} from "./schedules.ts";
export const fingerprint = (s: string) =>
  createHash("sha256").update(s).digest("hex");
export type Change = {
  id: string;
  factoryId: string;
  kind: "source" | "schedule";
  target: string;
  summary: string;
  beforeHash: string;
  afterHash: string;
  at: string;
  status: "started" | "applied" | "failed";
  message?: string;
};
export class FactoryControl {
  private tail: Promise<unknown> = Promise.resolve();
  constructor(
    private resolveFactory: (id: string) => Promise<Factory>,
    private cron: CronStore,
    private directory = join(homedir(), ".local/state/millwright/changes"),
  ) {}
  private serial<T>(fn: () => Promise<T>): Promise<T> {
    const next = this.tail.then(fn);
    this.tail = next.catch(() => {});
    return next;
  }
  private async prepare() {
    await mkdir(this.directory, { recursive: true, mode: 0o700 });
    if (
      (await realpath(this.directory)) !== this.directory ||
      (await stat(this.directory)).mode & 0o077
    )
      throw Error("Change directory must be private (0700)");
  }
  private async save(id: string, suffix: string, text: string) {
    const f = await open(join(this.directory, id + suffix), "wx", 0o600);
    try {
      await f.writeFile(text);
      await f.sync();
    } finally {
      await f.close();
    }
  }
  async list(factoryId: string) {
    await this.resolveFactory(factoryId);
    const { readdir } = await import("node:fs/promises");
    try {
      const files = (await readdir(this.directory))
        .filter((f) => f.endsWith(".json"))
        .sort()
        .reverse()
        .slice(0, 200);
      const rows = await Promise.all(
        files.map(async (f) => {
          try {
            return JSON.parse(
              await readFile(join(this.directory, f), "utf8"),
            ) as Change;
          } catch {
            return null;
          }
        }),
      );
      return rows
        .filter((r): r is Change => !!r && r.factoryId === factoryId)
        .sort((a, b) => b.at.localeCompare(a.at));
    } catch (error) {
      if ((error as NodeJS.ErrnoException).code === "ENOENT") return [];
      throw Error("Change history unavailable");
    }
  }
  async diff(factoryId: string, id: string) {
    if (!/^\d+-[a-f0-9-]{36}$/.test(id)) throw Error("Invalid change ID");
    const change = (await this.list(factoryId)).find((c) => c.id === id);
    if (!change) throw Error("Unknown change");
    const f = await this.resolveFactory(factoryId);
    let before = await boundedFile(
        join(this.directory, id + ".before"),
        128000,
      ),
      after = await boundedFile(join(this.directory, id + ".after"), 128000);
    if (change.kind === "source") {
      if (!evidenceSources(f).some((s) => s.id === change.target))
        throw Error("Source no longer registered");
    } else {
      const w = workers(f).find((w) => w.id === change.target);
      if (!w) throw Error("Worker removed");
      const own = (text: string) =>
        text
          .split("\n")
          .filter((l) => scriptCommands(w).includes(l.trim().split(/\s+/)[5]))
          .join("\n");
      before = own(before);
      after = own(after);
    }
    return { id, before, after, status: change.status };
  }
  private async record(change: Change) {
    const path = join(this.directory, change.id + ".json");
    const temp = path + "." + randomUUID();
    const f = await open(temp, "wx", 0o600);
    try {
      await f.writeFile(JSON.stringify(change));
      await f.sync();
    } finally {
      await f.close();
    }
    await rename(temp, path);
    const dir = await open(this.directory, "r");
    try {
      await dir.sync();
    } finally {
      await dir.close();
    }
  }
  private async tracked(
    factoryId: string,
    kind: Change["kind"],
    target: string,
    summary: string,
    before: string,
    after: string,
    apply: () => Promise<void>,
  ) {
    if (!summary.trim() || summary.length > 200 || summary.includes("\0"))
      throw Error("Use a short plain-language summary");
    await this.prepare();
    const change: Change = {
      id: Date.now() + "-" + randomUUID(),
      factoryId,
      kind,
      target,
      summary,
      beforeHash: fingerprint(before),
      afterHash: fingerprint(after),
      at: new Date().toISOString(),
      status: "started",
    };
    await this.save(change.id, ".before", before);
    await this.save(change.id, ".after", after);
    await this.record(change);
    try {
      await apply();
      change.status = "applied";
    } catch {
      change.status = "failed";
      change.message =
        "Write or verification failed. Inspect target and private recovery copy before retrying.";
    }
    await this.record(change);
    return change;
  }
  async writeSource(
    factoryId: string,
    evidenceId: string,
    expectedHash: string,
    content: string,
    summary: string,
  ) {
    return this.serial(async () => {
      if (Buffer.byteLength(content) > 64000 || content.includes("\0"))
        throw Error("Source exceeds 64KB or contains NUL");
      const factory = await this.resolveFactory(factoryId);
      const source = evidenceSources(factory).find((s) => s.id === evidenceId);
      if (!source) throw Error("Source is not registered in this factory");
      const target = await sourceTarget(source, true);
      const before = await boundedFile(target);
      if (fingerprint(before) !== expectedHash)
        throw Error("Source changed; read it again before editing");
      if (before === content) throw Error("No source changes");
      const mode = (await stat(target)).mode & 0o777;
      return this.tracked(
        factoryId,
        "source",
        evidenceId,
        summary,
        before,
        content,
        async () => {
          const current = await this.resolveFactory(factoryId);
          const registered = evidenceSources(current).find(
            (s) => s.id === evidenceId,
          );
          if (
            !registered ||
            JSON.stringify(registered) !== JSON.stringify(source) ||
            (await sourceTarget(registered, true)) !== target
          )
            throw Error("Registration or linked target changed");
          if (fingerprint(await boundedFile(target)) !== expectedHash)
            throw Error("Source changed");
          const temp = join(dirname(target), ".millwright-" + randomUUID());
          const file = await open(temp, "wx", mode);
          try {
            try {
              await file.writeFile(content);
              await file.chmod(mode);
              await file.sync();
            } finally {
              await file.close();
            }
            if (fingerprint(await boundedFile(target)) !== expectedHash)
              throw Error("Source changed");
            if (((await stat(target)).mode & 0o777) !== mode)
              throw Error("Source permissions changed");
            if ((await sourceTarget(source, true)) !== target)
              throw Error("Linked target changed");
            await rename(temp, target);
            const parent = await open(dirname(target), "r");
            try {
              await parent.sync();
            } finally {
              await parent.close();
            }
          } finally {
            await unlink(temp).catch(() => {});
          }
          if (fingerprint(await boundedFile(target)) !== fingerprint(content))
            throw Error("Verification failed");
        },
      );
    });
  }
  async patchSource(
    factoryId: string,
    evidenceId: string,
    expectedHash: string,
    oldText: string,
    newText: string,
    summary: string,
  ) {
    const f = await this.resolveFactory(factoryId);
    const source = evidenceSources(f).find((s) => s.id === evidenceId);
    if (!source) throw Error("Unknown source");
    const before = await boundedFile(await sourceTarget(source, true));
    if (!oldText || before.split(oldText).length !== 2)
      throw Error("Replacement must match exactly one nonempty region");
    return this.writeSource(
      factoryId,
      evidenceId,
      expectedHash,
      before.replace(oldText, () => newText),
      summary,
    );
  }
  async readCron(factoryId: string) {
    const f = await this.resolveFactory(factoryId);
    const cron = await this.cron.read();
    return {
      target: this.cron.label,
      fingerprint: fingerprint(cron),
      entries: workers(f).map((w) => ({
        workerId: w.id,
        lines: cron
          .split("\n")
          .filter(
            (l) =>
              !l.trim().startsWith("#") &&
              scriptCommands(w).includes(l.trim().split(/\s+/)[5]),
          ),
      })),
    };
  }
  async setSchedule(
    factoryId: string,
    workerId: string,
    schedule: string | null,
    expectedHash: string,
    summary: string,
  ) {
    return this.serial(async () => {
      if (!this.cron.canApply) throw Error("Schedule writes are disabled");
      const f = await this.resolveFactory(factoryId);
      const w = workers(f).find((w) => w.id === workerId);
      if (!w) throw Error("Worker not registered");
      if (w.scriptSource?.mode === "linked")
        await sourceTarget(
          evidenceSources(f).find((s) => s.id === w.id + ":script")!,
        );
      const before = await this.cron.read();
      if (fingerprint(before) !== expectedHash)
        throw Error("Crontab changed; read it again");
      const matching = before
        .split("\n")
        .filter(
          (l) =>
            !l.trim().startsWith("#") &&
            scriptCommands(w).includes(l.trim().split(/\s+/)[5]),
        );
      if (matching.length > 1) throw Error("Ambiguous cron entries");
      let after: string;
      if (schedule === null) {
        if (!matching.length) throw Error("No schedule to remove");
        after = before
          .split("\n")
          .filter((l) => l !== matching[0])
          .join("\n");
      } else if (matching.length) {
        const command = matching[0].trim().split(/\s+/)[5];
        after = replaceSchedule(before, command, schedule).after;
      } else {
        if (!/^\/[a-zA-Z0-9_./-]+$/.test(w.script))
          throw Error("Script path is not supported for direct scheduling");
        after =
          before +
          (before && !before.endsWith("\n") ? "\n" : "") +
          validateSchedule(schedule) +
          " " +
          w.script +
          "\n";
      }
      return this.tracked(
        factoryId,
        "schedule",
        workerId,
        summary,
        before,
        after,
        async () => {
          const current = await this.resolveFactory(factoryId);
          if (JSON.stringify(current) !== JSON.stringify(f))
            throw Error("Registration changed");
          if ((await this.cron.read()) !== before)
            throw Error("Crontab changed");
          await this.cron.write(after);
          if ((await this.cron.read()) !== after)
            throw Error("Verification failed");
        },
      );
    });
  }
}
export type WriteControl = {
  createWorker?: (
    input: import("./workspace-worker.ts").NewWorker,
  ) => ReturnType<typeof import("./workspace-worker.ts").createOwnedWorker>;
  patchSource: (
    evidenceId: string,
    expectedHash: string,
    oldText: string,
    newText: string,
    summary: string,
  ) => Promise<Change>;
  writeSource: (
    evidenceId: string,
    expectedHash: string,
    content: string,
    summary: string,
  ) => Promise<Change>;
  readCron: () => ReturnType<FactoryControl["readCron"]>;
  setSchedule: (
    workerId: string,
    schedule: string | null,
    expectedHash: string,
    summary: string,
  ) => Promise<Change>;
  history: () => Promise<Change[]>;
};
