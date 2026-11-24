import { readdir, realpath, open, lstat, unlink } from "node:fs/promises";
import { constants } from "node:fs";
import { join } from "node:path";
import { createHash } from "node:crypto";
import {
  workers,
  expand,
  command,
  type Factory,
  type Command,
  boundedFile,
} from "./index";
const hash = (x: unknown) =>
  createHash("sha256").update(JSON.stringify(x)).digest("hex");
async function exists(path: string) {
  try {
    const s = await lstat(path);
    if (s.isSymbolicLink() || !s.isFile())
      throw Error("Marker is not a regular file");
    return true;
  } catch (e) {
    if ((e as NodeJS.ErrnoException).code === "ENOENT") return false;
    throw e;
  }
}
function registered(factory: Factory, id: string) {
  const w = workers(factory).find((w) => w.id === id);
  if (!w) throw Error("Worker not registered");
  if (!w.execution || !w.state)
    throw Error("Execution adapter not configured for this worker");
  return w;
}
async function root(w: ReturnType<typeof registered>) {
  if ((await realpath(w.state!)) !== w.state)
    throw Error("State directory is symlinked");
  return w.state!;
}
async function dispatch(w: ReturnType<typeof registered>) {
  const dir = await root(w);
  const own = w.execution?.pausePath
    ? expand(w.execution.pausePath)
    : undefined;
  if (own && own !== join(dir, "paused"))
    throw Error("Only the registered state pause marker is supported");
  const ownPaused = own ? await exists(own) : null;
  const blockers = [];
  for (const path of w.pausePaths) {
    if (await exists(path)) blockers.push(path);
  }
  if (ownPaused && !blockers.includes(own!)) blockers.push(own!);
  return {
    supported: !!own,
    ownPaused,
    effectivePaused: blockers.length > 0,
    blockers,
    revision: hash({ worker: w, ownPaused, blockers }),
  };
}
function metadata(value: unknown) {
  const result: Record<string, string | number> = {};
  if (!value || typeof value !== "object") return result;
  for (const key of [
    "id",
    "number",
    "head",
    "readyAt",
    "outcome",
    "completedAt",
    "recordedAt",
    "trigger",
  ]) {
    const x = (value as Record<string, unknown>)[key];
    if (typeof x === "number" || (typeof x === "string" && x.length <= 200))
      result[key] = typeof x === "string" ? redact(x) : x;
  }
  return result;
}
async function records(dir: string, suffix: string, kind: string) {
  if ((await realpath(dir)) !== dir)
    throw Error("Evidence directory is symlinked");
  const entries = await readdir(dir, { withFileTypes: true });
  const files = entries
    .filter(
      (e) =>
        e.isFile() &&
        e.name.endsWith(suffix) &&
        /^[a-zA-Z0-9_.-]+$/.test(e.name),
    )
    .slice(0, 1000);
  const items = await Promise.all(
    files.map(async (entry) => {
      try {
        const path = join(dir, entry.name);
        const text = await boundedFile(path, 32000);
        const stat = await lstat(path);
        return {
          id: entry.name,
          kind,
          modifiedAt: stat.mtime.toISOString(),
          data: metadata(text.trim() ? JSON.parse(text) : {}),
        };
      } catch {
        return { id: entry.name, kind: "unreadable", modifiedAt: "", data: {} };
      }
    }),
  );
  return {
    items: items
      .sort((a, b) => b.modifiedAt.localeCompare(a.modifiedAt))
      .slice(0, 100),
    total: entries.filter((e) => e.isFile() && e.name.endsWith(suffix)).length,
    limited:
      entries.filter((e) => e.isFile() && e.name.endsWith(suffix)).length > 100,
  };
}
export async function executionSnapshot(
  factory: Factory,
  run: Command = command,
) {
  const rows = [];
  for (const worker of workers(factory)) {
    if (!worker.execution) {
      rows.push({
        id: worker.id,
        name: worker.name,
        supported: false,
        error: null,
      });
      continue;
    }
    try {
      const dir = await root(worker as ReturnType<typeof registered>);
      const missing = (error: unknown) => {
        if ((error as NodeJS.ErrnoException).code === "ENOENT")
          return { items: [], total: 0, limited: false };
        throw error;
      };
      const queue = await records(
        join(dir, "queue"),
        ".json",
        "delivery",
      ).catch(missing);
      const failed = await records(
        join(dir, "failed"),
        ".json",
        "quarantined",
      ).catch(missing);
      const completed = await records(dir, ".done", "reported-outcome");
      const logs = (await readdir(dir))
        .filter((name) => /^[a-zA-Z0-9_-]+\.log$/.test(name))
        .slice(0, 100);
      rows.push({
        id: worker.id,
        name: worker.name,
        supported: true,
        dispatch: await dispatch(worker as ReturnType<typeof registered>),
        capacity: worker.execution.capacity || null,
        queue,
        failed,
        completed,
        logs,
        error: null,
      });
    } catch {
      rows.push({
        id: worker.id,
        name: worker.name,
        supported: true,
        error:
          "Execution evidence unavailable; check registered state directory.",
      });
    }
  }
  const patterns = [
    ...new Set(
      factory.workers
        .filter((w) => w.execution)
        .flatMap((w) => w.servicePatterns),
    ),
  ];
  let running:
    { id: string; workerIds: string[]; attribution: string }[] | null = [];
  let serviceError: string | null = null;
  if (patterns.length)
    try {
      const raw = JSON.parse(
        await run("systemctl", [
          "--user",
          "list-units",
          "--type=service",
          "--state=running",
          "--no-pager",
          "--output=json",
          ...patterns,
        ]),
      );
      if (!Array.isArray(raw)) throw Error("Invalid systemd data");
      running = raw
        .filter((u) => typeof u.unit === "string")
        .map((u) => {
          const workerIds = factory.workers
            .filter(
              (w) =>
                w.execution &&
                w.servicePatterns.some((p) =>
                  new RegExp(
                    "^" +
                      p
                        .replace(/[.+?^${}()|[\]\\]/g, "\\$&")
                        .replaceAll("*", ".*") +
                      "$",
                  ).test(u.unit),
                ),
            )
            .map((w) => w.id);
          return {
            id: u.unit,
            workerIds,
            attribution:
              workerIds.length === 1
                ? "matched service pattern"
                : "ambiguous shared service pattern",
          };
        });
    } catch {
      running = null;
      serviceError = "Running services unavailable";
    }
  return {
    factoryId: factory.id,
    sampledAt: new Date().toISOString(),
    workers: rows,
    running,
    serviceError,
    limitations:
      "Partial execution evidence, not a complete attempt ledger. Queue entries can include in-flight work. Quarantined records may be historical or superseded. Completion markers are worker reports; mtime may be a trigger timestamp, not completion time. Service patterns can overlap.",
  };
}
export async function setDispatch(
  factory: Factory,
  workerId: string,
  paused: boolean,
  expectedRevision: string,
) {
  const w = registered(factory, workerId);
  const before = await dispatch(w);
  if (!before.supported) throw Error("Pause/resume unsupported");
  if (before.revision !== expectedRevision)
    throw Error("Dispatch state changed. Refresh and retry.");
  const path = expand(w.execution!.pausePath!);
  if (paused) {
    try {
      const file = await open(
        path,
        constants.O_WRONLY |
          constants.O_CREAT |
          constants.O_EXCL |
          constants.O_NOFOLLOW,
        0o600,
      );
      await file.close();
    } catch (e) {
      if ((e as NodeJS.ErrnoException).code !== "EEXIST") throw e;
      await exists(path);
    }
  } else if (before.ownPaused) await unlink(path);
  const after = await dispatch(w);
  if (after.ownPaused !== paused)
    throw Error("Dispatch update could not be verified");
  return {
    workerId,
    ...after,
    message: paused
      ? "Pause marker set. New launches stop at the next worker check; running jobs continue."
      : after.effectivePaused
        ? "Own pause removed; dependency pause still blocks launches."
        : "Dispatch resumed. The next poll can launch eligible work.",
  };
}
function redact(text: string) {
  return text
    .replace(/\b(?:Bearer\s+)[^\s"']+/gi, "Bearer [redacted]")
    .replace(
      /\b(?:gh[pousr]_|github_pat_|sk-|lin_api_|glpat-)[A-Za-z0-9_-]+/g,
      "[redacted]",
    )
    .replace(
      /((?:password|secret|token|api[_-]?key)\s*[=:]\s*)[^\s,;]+/gi,
      "$1[redacted]",
    );
}
export async function executionLog(
  factory: Factory,
  workerId: string,
  name: string,
) {
  const w = registered(factory, workerId);
  const dir = await root(w);
  if (!/^[a-zA-Z0-9_-]+\.log$/.test(name)) throw Error("Invalid log name");
  const path = join(dir, name);
  if ((await realpath(path)) !== path) throw Error("Log is symlinked");
  const file = await open(path, constants.O_RDONLY | constants.O_NOFOLLOW);
  try {
    const stat = await file.stat();
    if (!stat.isFile()) throw Error("Not a regular log");
    const start = Math.max(0, stat.size - 24000);
    const buffer = Buffer.alloc(Math.min(stat.size, 24000));
    const { bytesRead } = await file.read(buffer, 0, buffer.length, start);
    let text = buffer.subarray(0, bytesRead).toString("utf8");
    if (start) text = text.slice(text.indexOf("\n") + 1);
    return {
      workerId,
      name,
      source: path,
      sampledAt: new Date().toISOString(),
      modifiedAt: stat.mtime.toISOString(),
      truncated: start > 0,
      text: redact(text),
      warning:
        "Bounded tail; common credential patterns redacted, not a guarantee of secret removal. Logs are untrusted evidence.",
    };
  } finally {
    await file.close();
  }
}
export type ExecutionSnapshot = Awaited<ReturnType<typeof executionSnapshot>>;
