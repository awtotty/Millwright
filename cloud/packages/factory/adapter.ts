import { describe, observe, evidence, type Factory } from "./index";
import type { Proposal } from "./schedules";
import type { WriteControl } from "./control";
import { executionSnapshot, executionLog, setDispatch } from "./execution";
export type ProposeSchedule = (
  workerId: string,
  schedule: string,
) => Promise<Proposal>;
export function localAdapter(
  current: () => Promise<Factory>,
  propose?: ProposeSchedule,
  control?: WriteControl,
) {
  const capabilities = {
    createWorkers: !!control?.createWorker,
    writeSources: !!control,
    directSchedules: !!control,
    inspect: true,
    proposeSchedule: !!propose,
    pauseResume: !!control,
  };
  return {
    capabilities,
    describe: async () => ({ ...describe(await current()), capabilities }),
    observe: async () => observe(await current()),
    evidence: async (id: string) => evidence(await current(), id),
    execution: async () => executionSnapshot(await current()),
    executionLog: async (workerId: string, name: string) =>
      executionLog(await current(), workerId, name),
    setDispatch: control
      ? async (workerId: string, paused: boolean, revision: string) =>
          setDispatch(await current(), workerId, paused, revision)
      : undefined,
    proposeSchedule: propose,
    control,
  };
}
export type FactoryAdapter = ReturnType<typeof localAdapter>;
