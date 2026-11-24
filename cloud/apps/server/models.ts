import { ModelRuntime } from "@earendil-works/pi-coding-agent";
import { getSupportedThinkingLevels } from "@earendil-works/pi-ai/compat";
import { join } from "node:path";
import { homedir } from "node:os";
import { SettingsError, type AgentConfig } from "./settings";
export const createModelRuntime = () =>
  ModelRuntime.create({
    authPath:
      process.env.MILLWRIGHT_AUTH_PATH ||
      join(homedir(), ".pi/agent/auth.json"),
    modelsPath: join(homedir(), ".config/millwright/no-custom-models.json"),
  });
export async function modelCatalog() {
  const runtime = await createModelRuntime();
  const available = await runtime.getAvailable();
  return available
    .map((m) => ({
      provider: m.provider,
      id: m.id,
      name: m.name,
      thinking: getSupportedThinkingLevels(m),
      authentication: runtime.isUsingSubscription(m.provider)
        ? "subscription"
        : runtime.isUsingOAuth(m.provider)
          ? "OAuth"
          : "API key / configured credentials",
    }))
    .sort((a, b) =>
      (a.provider + "/" + a.id).localeCompare(b.provider + "/" + b.id),
    );
}
export type CatalogModel = Awaited<ReturnType<typeof modelCatalog>>[number];
export async function selectModel(runtime: ModelRuntime, config: AgentConfig) {
  if (!config.model)
    throw new SettingsError(
      "Choose a control-plane model in Settings before starting a chat.",
    );
  const selected = config.model;
  const available = await runtime.getAvailable();
  const model = available.find(
    (m) => m.provider === selected.provider && m.id === selected.id,
  );
  if (!model)
    throw new SettingsError(
      "The configured model is unavailable. Check Pi login or select another model in Settings. No fallback was used.",
    );
  if (!getSupportedThinkingLevels(model).includes(config.thinking))
    throw new SettingsError(
      "The configured reasoning effort is unsupported by this model. Update Settings.",
    );
  return model;
}
