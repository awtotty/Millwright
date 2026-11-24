import { it, expect, afterEach } from "vitest";
import { mkdtemp, rm, readFile, stat, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { tmpdir } from "node:os";
import {
  AgentSettings,
  defaultConfig,
  effectiveConfig,
  agentConfigSchema,
} from "./settings";
const roots: string[] = [];
afterEach(async () => {
  await Promise.all(
    roots.splice(0).map((p) => rm(p, { recursive: true, force: true })),
  );
});
async function fixture() {
  const root = await mkdtemp(join(tmpdir(), "mw-settings-"));
  roots.push(root);
  return new AgentSettings(join(root, "agent.json"));
}
it("starts with no model instead of selecting the first available", async () => {
  const s = await fixture();
  expect((await s.read()).data.defaults.model).toBeNull();
});
it("saves private configuration and honors per-factory inheritance", async () => {
  const s = await fixture();
  await s.save(
    null,
    { ...defaultConfig, model: { provider: "p", id: "small" } },
    "new",
  );
  let stored = await s.read();
  await s.save(
    "f",
    { ...defaultConfig, writeMode: "inspect" },
    stored.revision,
  );
  stored = await s.read();
  expect(effectiveConfig(stored.data, "other", {}).config.model?.id).toBe(
    "small",
  );
  expect(effectiveConfig(stored.data, "f", {}).config.writeMode).toBe(
    "inspect",
  );
  await s.save("f", null, stored.revision);
  expect(effectiveConfig((await s.read()).data, "f", {}).sources.model).toBe(
    "defaults",
  );
  expect((await stat(s.path)).mode & 0o777).toBe(0o600);
});
it("rejects stale saves and invalid limits without changing the file", async () => {
  const s = await fixture();
  await s.save(null, defaultConfig, "new");
  const before = await readFile(s.path, "utf8");
  await expect(
    s.save(
      null,
      { ...defaultConfig, maxSeconds: 0 },
      (await s.read()).revision,
    ),
  ).rejects.toThrow();
  await expect(s.save(null, defaultConfig, "new")).rejects.toThrow("changed");
  expect(await readFile(s.path, "utf8")).toBe(before);
  expect(() =>
    agentConfigSchema.parse({ ...defaultConfig, retries: 50 }),
  ).toThrow();
});
it("reports environment precedence without silently choosing a model", () => {
  const store = { defaults: defaultConfig, overrides: {} };
  expect(() =>
    effectiveConfig(store, "f", { MILLWRIGHT_PROVIDER: "p" }),
  ).toThrow("both");
  const result = effectiveConfig(store, "f", {
    MILLWRIGHT_PROVIDER: "p",
    MILLWRIGHT_MODEL: "specific",
    MILLWRIGHT_READ_ONLY: "1",
  });
  expect(result.config.model).toEqual({ provider: "p", id: "specific" });
  expect(result.config.writeMode).toBe("inspect");
  expect(result.sources.model).toBe("environment");
});
it("does not treat inherited object keys as factory overrides", () => {
  const value = effectiveConfig(
    { defaults: defaultConfig, overrides: {} },
    "constructor",
    {},
  );
  expect(value.sources.model).toBe("defaults");
  expect(value.config.model).toBeNull();
});
it("does not overwrite malformed configuration", async () => {
  const s = await fixture();
  await writeFile(s.path, "broken");
  await expect(s.save(null, defaultConfig, "new")).rejects.toThrow();
  expect(await readFile(s.path, "utf8")).toBe("broken");
});
