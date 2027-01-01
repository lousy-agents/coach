import { report } from "../proof.ts";

await report(async () => {
  const { recordSummary } = await import("../../src/services/history.ts");
  const summary = { name: "x", actions: { move: 1, store: 0, donate: 0, leave: 0 }, rooms: [] };
  let written = false;
  await recordSummary("unused", summary, new Date(0), async () => {
    await new Promise((done) => setTimeout(done, 20));
    written = true;
  });
  return written;
});
