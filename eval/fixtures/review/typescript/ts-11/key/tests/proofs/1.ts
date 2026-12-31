import { report } from "../proof.ts";

await report(async () => {
  const { inBatches } = await import("../../src/model/batches.ts");
  const items = [1, 2, 3];
  if (inBatches(items, 2).length !== 2) throw new Error("the batches are wrong");
  return items.length === 3;
});
