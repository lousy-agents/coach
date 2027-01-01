import { report } from "../proof.ts";

await report(async () => {
  const { appendLine } = await import("../../src/stores/historyFile.ts");
  let closed = 0;
  const close = async () => { closed += 1; };
  const failing = async () => ({
    appendFile: async () => { throw new Error("disk full"); },
    sync: async () => {},
    close,
    [Symbol.asyncDispose]: close,
  });
  await appendLine("unused", "line", failing).catch(() => {});
  return closed === 1;
});
