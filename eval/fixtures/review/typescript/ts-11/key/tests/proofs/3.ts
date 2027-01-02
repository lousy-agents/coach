import { report } from "../proof.ts";

await report(async () => {
  const { isFresh } = await import("../../src/stores/answers.ts");
  const hour = 3_600_000;
  return isFresh(0, 23 * hour) && !isFresh(0, 24 * hour);
});
