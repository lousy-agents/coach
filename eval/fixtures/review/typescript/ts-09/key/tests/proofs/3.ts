import { report } from "../proof.ts";

await report(async () => {
  const { toKilogram } = await import("../../src/model/totals.ts");
  return toKilogram(1.234) === 1.234 && toKilogram(0.0004) === 0;
});
