import type { ToolDefinition } from "@earendil-works/pi-coding-agent";
export function toolBudget(max: number) {
  let calls = 0;
  return {
    reset: () => {
      calls = 0;
    },
    wrap: (tool: ToolDefinition<any, any>): ToolDefinition<any, any> => ({
      ...tool,
      execute: async (...args) => {
        if (args[2]?.aborted) throw Error("Request cancelled");
        if (++calls > max) throw Error("Tool-call limit reached");
        return tool.execute(...args);
      },
    }),
  };
}
