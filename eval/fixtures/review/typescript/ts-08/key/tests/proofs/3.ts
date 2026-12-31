import { report } from "../proof.ts";

await report(async () => {
  const { withRetry } = await import("../../src/services/retry.ts");
  let calls = 0;
  await withRetry(async () => {
    calls += 1;
    throw Object.assign(new Error("busy"), { status: 503 });
  }, 1).catch(() => {});
  return calls === 4;
});
