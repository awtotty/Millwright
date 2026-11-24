import { realpath, stat } from "node:fs/promises";
import {
  createReadToolDefinition,
  createWriteToolDefinition,
  createEditToolDefinition,
  createBashToolDefinition,
  createGrepToolDefinition,
  createFindToolDefinition,
  createLsToolDefinition,
  type ToolDefinition,
} from "@earendil-works/pi-coding-agent";
import { expand, type Factory } from "../../packages/factory/index";
import { SettingsError } from "./settings";
export async function factoryDirectory(factory: Factory) {
  const configured = factory.workingDirectory || factory.workspace;
  if (!configured)
    throw new SettingsError(
      "Set workingDirectory or workspace in this factory registration before using full control.",
    );
  const cwd = await realpath(expand(configured));
  if (!(await stat(cwd)).isDirectory())
    throw new SettingsError("Factory working directory is unavailable");
  return cwd;
}
// Standard Pi implementations, named explicitly so they cannot collide with SDK defaults.
// cwd is context, NOT a sandbox: these have the server process's OS permissions.
export function factoryHostTools(cwd: string): ToolDefinition<any, any>[] {
  return [
    createReadToolDefinition(cwd),
    createWriteToolDefinition(cwd),
    createEditToolDefinition(cwd),
    createBashToolDefinition(cwd),
    createGrepToolDefinition(cwd),
    createFindToolDefinition(cwd),
    createLsToolDefinition(cwd),
  ].map((tool) => ({
    ...tool,
    name: "factory_" + tool.name,
    label: "Factory " + tool.label,
    description:
      tool.description +
      " Runs with host-user permissions; factory working directory is not an isolation boundary.",
  })) as unknown as ToolDefinition<any, any>[];
}
