import { report } from "../proof.ts";

await report(async () => {
  const { withRetry } = await import("../../src/services/retry.ts");
  let calls = 0;
  await withRetry(async () => {
    calls += 1;
    if (calls === 1) throw Object.assign(new Error("broken"), { status: 500 });
  }, 1).catch(() => {});
  return calls === 2;
});
