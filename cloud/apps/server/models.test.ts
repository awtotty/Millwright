import { it, expect, vi } from "vitest";
import { selectModel } from "./models";
import { defaultConfig } from "./settings";
import type { ModelRuntime } from "@earendil-works/pi-coding-agent";
const small = {
  provider: "test",
  id: "small",
  name: "Small",
  api: "openai-completions",
  reasoning: false,
};
it("requires an explicit selection without querying available models first", async () => {
  const getAvailable = vi.fn();
  await expect(
    selectModel({ getAvailable } as unknown as ModelRuntime, defaultConfig),
  ).rejects.toThrow("Settings");
  expect(getAvailable).not.toHaveBeenCalled();
});
it("uses the exact selected model, never the first available", async () => {
  const expensive = { ...small, id: "expensive" };
  const runtime = {
    getAvailable: async () => [expensive, small],
  } as unknown as ModelRuntime;
  expect(
    await selectModel(runtime, {
      ...defaultConfig,
      model: { provider: "test", id: "small" },
    }),
  ).toBe(small);
  await expect(
    selectModel(runtime, {
      ...defaultConfig,
      model: { provider: "test", id: "missing" },
    }),
  ).rejects.toThrow("No fallback");
});
it("rejects unsupported reasoning instead of silently clamping it", async () => {
  await expect(
    selectModel(
      { getAvailable: async () => [small] } as unknown as ModelRuntime,
      {
        ...defaultConfig,
        model: { provider: "test", id: "small" },
        thinking: "high",
      },
    ),
  ).rejects.toThrow("unsupported");
});
