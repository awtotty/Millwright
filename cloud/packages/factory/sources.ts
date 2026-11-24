import { realpath } from "node:fs/promises";
import { resolve, relative, isAbsolute } from "node:path";
export type SourcePolicy = {
  mode: "owned" | "linked";
  access?: "read-only" | "read-write";
  target?: string;
};
export type Source = {
  path: string;
  policy?: SourcePolicy;
  workspace?: string;
};
export async function sourceTarget(source: Source, write = false) {
  const policy = source.policy;
  const canonical = await realpath(source.path);
  if (policy?.mode === "linked") {
    if (
      !policy.target ||
      canonical !== resolve(policy.target) ||
      (await realpath(policy.target)) !== resolve(policy.target)
    )
      throw Error("Linked source target changed or was not approved");
    if (write && policy.access !== "read-write")
      throw Error("Linked source is read-only");
    return canonical;
  }
  if (canonical !== resolve(source.path))
    throw Error("Symlinked source rejected");
  if (policy?.mode === "owned") {
    if (
      !source.workspace ||
      (await realpath(source.workspace)) !== resolve(source.workspace)
    )
      throw Error("Owned source needs a canonical workspace");
    const rel = relative(source.workspace, canonical);
    if (
      !rel ||
      rel.startsWith("..") ||
      isAbsolute(rel) ||
      !["scripts", "skills"].includes(rel.split("/")[0])
    )
      throw Error("Owned source escapes workspace source directories");
  }
  if (write && policy?.access === "read-only")
    throw Error("Source is read-only");
  return canonical;
}
