import { report } from "../proof.ts";

await report(async () => {
  const { withRetry } = await import("../../src/services/retry.ts");
  const times: number[] = [];
  await withRetry(async () => {
    times.push(performance.now());
    if (times.length === 1) throw Object.assign(new Error("busy"), { status: 429 });
  }, 100);
  const [first = 0, second = 0] = times;
  return second - first > 50;
});
