import {
  mkdir,
  readFile,
  realpath,
  open,
  rename,
  unlink,
} from "node:fs/promises";
import { join, dirname, resolve } from "node:path";
import { homedir } from "node:os";
import { createHash, randomUUID } from "node:crypto";
import { z } from "zod";
export const agentConfigSchema = z
  .object({
    model: z
      .object({
        provider: z.string().min(1).max(100),
        id: z.string().min(1).max(256),
      })
      .nullable(),
    thinking: z.enum(["off", "minimal", "low", "medium", "high", "xhigh"]),
    writeMode: z.enum(["inspect", "direct"]),
    instructions: z.string().max(8000),
    verbosity: z.enum(["concise", "normal", "detailed"]),
    maxSeconds: z.number().int().min(10).max(600),
    maxToolCalls: z.number().int().min(1).max(50),
    maxOutputChars: z.number().int().min(1000).max(100000),
    retries: z.number().int().min(0).max(2),
  })
  .strict();
export type AgentConfig = z.infer<typeof agentConfigSchema>;
export const defaultConfig: AgentConfig = {
  model: null,
  thinking: "off",
  writeMode: "direct",
  instructions: "",
  verbosity: "concise",
  maxSeconds: 90,
  maxToolCalls: 12,
  maxOutputChars: 24000,
  retries: 0,
};
const storeSchema = z
  .object({
    defaults: agentConfigSchema,
    overrides: z.record(z.string().regex(/^[a-z0-9-]+$/), agentConfigSchema),
  })
  .strict();
export class SettingsError extends Error {}
export function effectiveConfig(
  data: z.infer<typeof storeSchema>,
  factoryId: string,
  env: NodeJS.ProcessEnv = process.env,
) {
  const overridden = Object.hasOwn(data.overrides, factoryId);
  const base = overridden ? data.overrides[factoryId] : data.defaults;
  const config = structuredClone(base);
  const origin = overridden ? "factory" : "defaults";
  const sources = { model: origin, writeMode: origin, behavior: origin };
  if (env.MILLWRIGHT_PROVIDER || env.MILLWRIGHT_MODEL) {
    if (!env.MILLWRIGHT_PROVIDER || !env.MILLWRIGHT_MODEL)
      throw new SettingsError(
        "Set both MILLWRIGHT_PROVIDER and MILLWRIGHT_MODEL, or remove both and choose a model in Settings.",
      );
    config.model = {
      provider: env.MILLWRIGHT_PROVIDER,
      id: env.MILLWRIGHT_MODEL,
    };
    sources.model = "environment";
  }
  if (env.MILLWRIGHT_READ_ONLY === "1") {
    config.writeMode = "inspect";
    sources.writeMode = "environment";
  }
  return { config, sources };
}
export class AgentSettings {
  private tail: Promise<unknown> = Promise.resolve();
  constructor(
    readonly path = resolve(
      process.env.MILLWRIGHT_SETTINGS ||
        join(homedir(), ".config/millwright/agent.json"),
    ),
  ) {}
  async read() {
    let text: string;
    try {
      if ((await realpath(this.path)) !== this.path)
        throw new SettingsError("Settings file must not be symlinked");
      text = await readFile(this.path, "utf8");
      if (Buffer.byteLength(text) > 256000)
        throw new SettingsError("Settings file too large");
    } catch (e) {
      if ((e as NodeJS.ErrnoException).code !== "ENOENT") throw e;
      return {
        data: {
          defaults: structuredClone(defaultConfig),
          overrides: {} as Record<string, AgentConfig>,
        },
        revision: "new",
      };
    }
    return {
      data: storeSchema.parse(JSON.parse(text)),
      revision: createHash("sha256").update(text).digest("hex"),
    };
  }
  async effective(id: string) {
    const stored = await this.read();
    return { ...effectiveConfig(stored.data, id), revision: stored.revision };
  }
  save(factoryId: string | null, config: AgentConfig | null, revision: string) {
    const run = this.tail.then(async () => {
      const stored = await this.read();
      if (stored.revision !== revision)
        throw new SettingsError("Settings changed. Reload before saving.");
      if (factoryId === null) {
        if (!config) throw new SettingsError("Defaults cannot inherit");
        stored.data.defaults = agentConfigSchema.parse(config);
      } else {
        if (!/^[a-z0-9-]+$/.test(factoryId))
          throw new SettingsError("Invalid factory ID");
        if (config)
          stored.data.overrides[factoryId] = agentConfigSchema.parse(config);
        else delete stored.data.overrides[factoryId];
      }
      const text = JSON.stringify(stored.data, null, 2) + "\n";
      if (Buffer.byteLength(text) > 256000)
        throw new SettingsError("Settings file too large");
      await mkdir(dirname(this.path), { recursive: true, mode: 0o700 });
      if ((await realpath(dirname(this.path))) !== dirname(this.path))
        throw new SettingsError("Settings directory must not be symlinked");
      const temp = this.path + "." + randomUUID();
      const file = await open(temp, "wx", 0o600);
      try {
        await file.writeFile(text);
        await file.sync();
      } finally {
        await file.close();
      }
      try {
        if ((await this.read()).revision !== revision)
          throw new SettingsError("Settings changed. Reload before saving.");
        await rename(temp, this.path);
        const directory = await open(dirname(this.path), "r");
        try {
          await directory.sync();
        } finally {
          await directory.close();
        }
      } finally {
        await unlink(temp).catch(() => {});
      }
      return this.read();
    });
    this.tail = run.catch(() => {});
    return run;
  }
}
