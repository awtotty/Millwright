import {
  mkdir,
  readdir,
  realpath,
  readFile,
  writeFile,
  rm,
} from "node:fs/promises";
import { join, resolve } from "node:path";
import { homedir } from "node:os";
import { z } from "zod";
export const workspaceRoot = () =>
  resolve(
    process.env.MILLWRIGHT_WORKSPACES ||
      join(homedir(), ".local/share/millwright/factories"),
  );
export async function manifests() {
  const root = workspaceRoot();
  try {
    if ((await realpath(root)) !== root)
      throw Error("Workspace root must not be symlinked");
  } catch (e) {
    if ((e as NodeJS.ErrnoException).code === "ENOENT") return [];
    throw e;
  }
  const dirs = await readdir(root, { withFileTypes: true });
  const result: unknown[] = [];
  for (const dir of dirs) {
    if (!dir.isDirectory()) continue;
    const folder = join(root, dir.name);
    const path = join(folder, "factory.json");
    let text: string;
    try {
      if ((await realpath(path)) !== path)
        throw Error("Workspace manifest must not be symlinked");
      text = await readFile(path, "utf8");
    } catch (e) {
      if ((e as NodeJS.ErrnoException).code === "ENOENT") continue;
      throw e;
    }
    if (Buffer.byteLength(text) > 256000)
      throw Error("Workspace manifest too large");
    const data = JSON.parse(text);
    if (data.id !== dir.name) throw Error("Workspace ID mismatch");
    result.push({
      ...data,
      workspace: folder,
      workers: (data.workers || []).map((w: any) => ({
        ...w,
        scriptSource: w.scriptSource || { mode: "owned" },
        skills: (w.skills || []).map((s: any) => ({
          ...s,
          source: s.source || { mode: "owned" },
        })),
      })),
    });
  }
  return result;
}
export async function createWorkspace(id: string, name: string) {
  z.string()
    .regex(/^[a-z0-9-]+$/)
    .max(64)
    .parse(id);
  z.string().min(1).max(100).parse(name);
  const root = workspaceRoot();
  await mkdir(root, { recursive: true, mode: 0o700 });
  if ((await realpath(root)) !== root)
    throw Error("Workspace root must be canonical");
  const path = join(root, id);
  await mkdir(path, { mode: 0o700 });
  try {
    await mkdir(join(path, "scripts"), { mode: 0o700 });
    await mkdir(join(path, "skills"), { mode: 0o700 });
    const manifest = {
      id,
      name,
      hostId: "local",
      workspace: path,
      workers: [],
      connections: [],
    };
    await writeFile(
      join(path, "factory.json"),
      JSON.stringify(manifest, null, 2) + "\n",
      { flag: "wx", mode: 0o600 },
    );
    return manifest;
  } catch (error) {
    await rm(path, { recursive: true, force: true });
    throw error;
  }
}
