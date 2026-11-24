import { readFile, realpath, open, rename, unlink } from "node:fs/promises";
import { join } from "node:path";
import { randomUUID } from "node:crypto";
import { z } from "zod";
import { workspaceRoot } from "./workspaces.ts";
import type { Factory } from "./index.ts";
const id = z
  .string()
  .regex(/^[a-z0-9-]+$/)
  .max(64);
export const newWorkerSchema = z.object({
  id,
  name: z.string().min(1).max(100),
  purpose: z.string().min(1).max(300),
  extension: z.enum(["sh", "py", "js", "mjs"]).default("sh"),
  script: z.string().max(64000),
  skills: z
    .array(
      z.object({
        id,
        name: z.string().min(1).max(100),
        content: z.string().max(64000),
      }),
    )
    .max(20)
    .default([]),
});
export type NewWorker = z.input<typeof newWorkerSchema>;
let pending: Promise<unknown> = Promise.resolve();
export function createOwnedWorker(factory: Factory, input: NewWorker) {
  const run = pending.then(() => createOwnedWorkerUnlocked(factory, input));
  pending = run.catch(() => {});
  return run;
}
async function createOwnedWorkerUnlocked(factory: Factory, input: NewWorker) {
  const v = newWorkerSchema.parse(input);
  const folder = join(workspaceRoot(), factory.id);
  if (factory.workspace !== folder || (await realpath(folder)) !== folder)
    throw Error("Worker creation requires a managed workspace");
  for (const dir of ["scripts", "skills"])
    if ((await realpath(join(folder, dir))) !== join(folder, dir))
      throw Error("Source directory is symlinked");
  if (factory.workers.some((w) => w.id === v.id))
    throw Error("Worker already registered");
  if (new Set(v.skills.map((s) => s.id)).size !== v.skills.length)
    throw Error("Duplicate skill IDs");
  const path = join(folder, "factory.json");
  if ((await realpath(path)) !== path) throw Error("Manifest is symlinked");
  const before = await readFile(path, "utf8");
  const manifest = JSON.parse(before);
  if (manifest.workers.some((w: { id: string }) => w.id === v.id))
    throw Error("Worker already registered");
  const script = "scripts/" + v.id + "." + v.extension;
  const skills = v.skills.map((s) => ({
    id: s.id,
    name: s.name,
    path: "skills/" + v.id + "-" + s.id + ".md",
    source: { mode: "owned" },
  }));
  const write = async (path: string, content: string, mode: number) => {
    if (Buffer.byteLength(content) > 64000 || content.includes("\0"))
      throw Error("Invalid source content");
    const file = await open(join(folder, path), "wx", mode);
    try {
      await file.writeFile(content);
      await file.sync();
    } finally {
      await file.close();
    }
  };
  // Exclusive file creation never overwrites an existing or linked file.
  await write(script, v.script, 0o700);
  for (let i = 0; i < skills.length; i++)
    await write(skills[i].path, v.skills[i].content, 0o600);
  const worker = {
    id: v.id,
    name: v.name,
    purpose: v.purpose,
    script,
    scriptSource: { mode: "owned" },
    skills,
    pausePaths: [],
    flags: [],
    servicePatterns: [],
  };
  manifest.workers.push(worker);
  const temp = path + "." + randomUUID();
  const file = await open(temp, "wx", 0o600);
  try {
    await file.writeFile(JSON.stringify(manifest, null, 2) + "\n");
    await file.sync();
  } finally {
    await file.close();
  }
  try {
    if ((await readFile(path, "utf8")) !== before)
      throw Error("Manifest changed; inspect created files before retrying");
    await rename(temp, path);
  } finally {
    await unlink(temp).catch(() => {});
  }
  return {
    worker,
    workspace: folder,
    scheduled: false,
    message:
      "Created owned sources and registered worker. No cron entry was installed.",
  };
}
