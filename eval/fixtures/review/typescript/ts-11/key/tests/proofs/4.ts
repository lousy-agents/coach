import { report } from "../proof.ts";

const TIME = 54_321;

await report(async () => {
  const running = new Set<NodeJS.Timeout>();
  const start = globalThis.setTimeout;
  const stop = globalThis.clearTimeout;
  Object.assign(globalThis, {
    setTimeout: (call: () => void, time: number) => {
      const timer = start(call, time);
      if (time === TIME) running.add(timer);
      return timer;
    },
    clearTimeout: (timer: NodeJS.Timeout) => {
      running.delete(timer);
      stop(timer);
    },
  });
  Object.assign(process.env, { BOOK_INDEX: "http://127.0.0.1:1" });
  const { askIndex } = await import("../../src/stores/bookIndex.ts");
  const refused = await askIndex(["Tides"], TIME).then(() => false, () => true);
  if (!refused) throw new Error("something answered");
  return [...running].every((timer) => !timer.hasRef());
});
