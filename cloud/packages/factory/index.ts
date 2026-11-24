import { readFile, realpath, stat, readdir } from "node:fs/promises";
import { homedir } from "node:os";
import { resolve, join, isAbsolute } from "node:path";
import { sourceTarget, type Source } from "./sources.ts";
import { execFile } from "node:child_process";
import { promisify } from "node:util";
import { createHash } from "node:crypto";
import { z } from "zod";
import { manifests } from "./workspaces.ts";
const exec = promisify(execFile);
const id = z.string().regex(/^[a-z0-9-]+$/);
const policySchema = z
  .object({
    mode: z.enum(["owned", "linked"]),
    access: z.enum(["read-only", "read-write"]).optional(),
    target: z.string().optional(),
  })
  .refine(
    (p) =>
      p.mode !== "linked" ||
      (!!p.target && (isAbsolute(p.target) || p.target.startsWith("~/"))),
    "Linked sources require an explicit absolute approved target",
  );
const workerSchema = z.object({
  id,
  name: z.string(),
  purpose: z.string(),
  script: z.string(),
  scriptSource: policySchema.optional(),
  skills: z
    .array(
      z.object({
        id,
        name: z.string(),
        path: z.string(),
        source: policySchema.optional(),
      }),
    )
    .default([]),
  state: z.string().optional(),
  execution: z
    .object({
      kind: z.literal("local-files"),
      pausePath: z.string().optional(),
      capacity: z.string().max(500).optional(),
    })
    .optional(),
  pausePaths: z.array(z.string()).default([]),
  flags: z
    .array(z.object({ id, name: z.string(), path: z.string() }))
    .default([]),
  servicePatterns: z
    .array(z.string().regex(/^[a-zA-Z0-9][a-zA-Z0-9*_.-]*$/))
    .default([]),
  notes: z.string().optional(),
});
const schema = z.array(
  z.object({
    id,
    name: z.string(),
    hostId: z.literal("local"),
    workspace: z.string().optional(),
    workingDirectory: z.string().optional(),
    workers: z.array(workerSchema),
    connections: z.array(z.string()).default([]),
    notes: z.string().optional(),
  }),
);
export type Factory = z.infer<typeof schema>[number];
export const expand = (p: string) =>
  resolve(p.startsWith("~/") ? join(homedir(), p.slice(2)) : p);
export { schema as factoryListSchema };
export async function loadFactories(
  path = process.env.MILLWRIGHT_CONFIG || "config/factories.example.json",
) {
  const base = JSON.parse(await readFile(path, "utf8"));
  const result = schema.parse([...schema.parse(base), ...(await manifests())]);
  const unique = (ids: string[]) => new Set(ids).size === ids.length;
  if (!unique(result.map((f) => f.id))) throw Error("Duplicate factory IDs");
  for (const f of result) {
    if (!unique(f.workers.map((w) => w.id)))
      throw Error("Duplicate worker IDs");
    for (const w of f.workers)
      if (
        !unique(w.skills.map((s) => s.id)) ||
        !unique(w.flags.map((s) => s.id))
      )
        throw Error("Duplicate component IDs");
  }
  return result;
}
function sourcePath(f: Factory, path: string) {
  return f.workspace && !isAbsolute(path) && !path.startsWith("~/")
    ? resolve(expand(f.workspace), path)
    : expand(path);
}
export function workers(f: Factory) {
  return f.workers.map((w) => ({
    ...w,
    script: sourcePath(f, w.script),
    scriptSource: w.scriptSource
      ? {
          ...w.scriptSource,
          target: w.scriptSource.target
            ? expand(w.scriptSource.target)
            : undefined,
        }
      : undefined,
    skills: w.skills.map((s) => ({
      ...s,
      path: sourcePath(f, s.path),
      source: s.source
        ? {
            ...s.source,
            target: s.source.target ? expand(s.source.target) : undefined,
          }
        : undefined,
    })),
    state: w.state ? expand(w.state) : undefined,
    pausePaths: w.pausePaths.map(expand),
    flags: w.flags.map((flag) => ({ ...flag, path: expand(flag.path) })),
  }));
}
export function scriptCommands(w: ReturnType<typeof workers>[number]) {
  return w.scriptSource?.mode === "linked" && w.scriptSource.target
    ? [w.script, w.scriptSource.target]
    : [w.script];
}
export async function boundedFile(path: string, limit = 64000) {
  const canonical = await realpath(path);
  if (canonical !== resolve(path)) throw Error("Symlinked source rejected");
  const s = await stat(canonical);
  if (!s.isFile() || s.size > limit)
    throw Error("Source unavailable or too large");
  return readFile(canonical, "utf8");
}
export function evidenceSources(f: Factory) {
  return workers(f).flatMap((w) => [
    {
      id: w.id + ":script",
      name: w.name + " script",
      path: w.script,
      policy: w.scriptSource,
      workspace: f.workspace ? expand(f.workspace) : undefined,
    },
    ...w.skills.map((s) => ({
      id: w.id + ":skill:" + s.id,
      name: s.name,
      path: s.path,
      policy: s.source,
      workspace: f.workspace ? expand(f.workspace) : undefined,
    })),
  ]);
}
export async function evidence(f: Factory, id: string) {
  const source = evidenceSources(f).find((s) => s.id === id);
  if (!source) throw Error("Unknown evidence");
  const target = await sourceTarget(source);
  const text = await boundedFile(target);
  return {
    ...source,
    resolvedTarget: target,
    writable:
      source.policy?.mode === "linked"
        ? source.policy.access === "read-write"
        : source.policy?.access !== "read-only",
    fingerprint: createHash("sha256").update(text).digest("hex"),
    sampledAt: new Date().toISOString(),
    excerpt: text,
    truncated: false,
  };
}
async function present(path: string) {
  try {
    await stat(path);
    return true;
  } catch (e) {
    if ((e as NodeJS.ErrnoException).code === "ENOENT") return false;
    throw e;
  }
}
async function fileStatus(source: Source) {
  try {
    const canonical = await sourceTarget(source);
    return (await stat(canonical)).isFile()
      ? ("available" as const)
      : ("unavailable" as const);
  } catch (e) {
    return (e as NodeJS.ErrnoException).code === "ENOENT"
      ? ("missing" as const)
      : ("unavailable" as const);
  }
}
async function count(path: string) {
  try {
    return (await readdir(path)).filter((x) => x.endsWith(".json")).length;
  } catch {
    return null;
  }
}
export type Command = (file: string, args: string[]) => Promise<string>;
export const command: Command = async (file, args) =>
  (
    await exec(file, args, {
      timeout: 5000,
      maxBuffer: 128000,
      encoding: "utf8",
    })
  ).stdout;
export async function observe(f: Factory, run: Command = command) {
  const errors: string[] = [];
  let cron: string | null = null,
    services: string | null = "";
  try {
    cron = await run("crontab", ["-l"]);
  } catch {
    errors.push("Crontab unavailable");
  }
  const patterns = [...new Set(f.workers.flatMap((w) => w.servicePatterns))];
  if (patterns.length)
    try {
      services = await run("systemctl", [
        "--user",
        "list-units",
        "--type=service",
        "--state=running",
        "--no-pager",
        "--no-legend",
        ...patterns,
      ]);
    } catch {
      services = null;
      errors.push("Agent service observation unavailable");
    }
  const result = await Promise.all(
    workers(f).map(async (w) => {
      const sources = evidenceSources(f);
      const scriptStatus = await fileStatus(
        sources.find((s) => s.id === w.id + ":script")!,
      );
      const skills = await Promise.all(
        w.skills.map(async (s) => ({
          ...s,
          status: await fileStatus(
            sources.find((source) => source.id === w.id + ":skill:" + s.id)!,
          ),
        })),
      );
      const schedule =
        cron === null
          ? null
          : cron
              .split("\n")
              .filter(
                (l) =>
                  !l.trim().startsWith("#") &&
                  scriptCommands(w).includes(l.trim().split(/\s+/)[5]),
              )
              .map((l) => l.trim().split(/\s+/).slice(0, 5).join(" "));
      let paused: boolean | null = null;
      const flags = await Promise.all(
        w.flags.map(async (flag) => {
          try {
            return { ...flag, enabled: await present(flag.path) };
          } catch {
            return { ...flag, enabled: null };
          }
        }),
      );
      try {
        paused = (await Promise.all(w.pausePaths.map(present))).some(Boolean);
      } catch {}
      const status =
        scriptStatus !== "available" ||
        skills.some((s) => s.status !== "available")
          ? "unavailable"
          : paused === null || schedule === null
            ? "unknown"
            : paused
              ? "paused"
              : schedule.length
                ? "scheduled"
                : "unscheduled";
      return {
        ...w,
        skills,
        scriptStatus,
        status,
        paused,
        schedule,
        flags,
        queueEntries: w.state ? await count(join(w.state, "queue")) : null,
        quarantinedInputs: w.state
          ? await count(join(w.state, "failed"))
          : null,
      };
    }),
  );
  return {
    factoryId: f.id,
    sampledAt: new Date().toISOString(),
    workers: result,
    services:
      services === null ? null : services.trim().split("\n").filter(Boolean),
    errors,
    note: "Schedule presence is not proof of successful polling. Queue entries may include active work. Service patterns may overlap; attribution is not guaranteed. No complete execution history is available.",
  };
}
export function describe(f: Factory) {
  return { ...f, workers: workers(f), evidenceSources: evidenceSources(f) };
}
export type Description = ReturnType<typeof describe> & {
  agent?: { model: { provider: string; id: string } | null };
  capabilities?: {
    writeSources: boolean;
    directSchedules: boolean;
    createWorkers?: boolean;
  };
};
export type Observation = Awaited<ReturnType<typeof observe>>;
export type Evidence = Awaited<ReturnType<typeof evidence>>;
