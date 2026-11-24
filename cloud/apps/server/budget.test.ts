import { it, expect, vi } from "vitest";
import { toolBudget } from "./budget";
import { Type } from "@sinclair/typebox";
import type { ToolDefinition } from "@earendil-works/pi-coding-agent";
it("blocks tools before execution when exhausted or cancelled and resets each turn", async () => {
  const run = vi.fn(async () => ({ content: [], details: {} }));
  const budget = toolBudget(1);
  const tool = budget.wrap({
    name: "write",
    label: "Write",
    description: "Test",
    parameters: Type.Object({}),
    execute: run,
  } as ToolDefinition);
  const call = () => tool.execute("id", {}, undefined, undefined, {} as any);
  await call();
  await expect(call()).rejects.toThrow("limit");
  expect(run).toHaveBeenCalledTimes(1);
  budget.reset();
  await call();
  expect(run).toHaveBeenCalledTimes(2);
  await expect(
    tool.execute("id", {}, AbortSignal.abort(), undefined, {} as any),
  ).rejects.toThrow("cancelled");
  expect(run).toHaveBeenCalledTimes(2);
});
