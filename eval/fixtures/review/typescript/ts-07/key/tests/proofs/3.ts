import { report } from "../proof.ts";

await report(async () => {
  const { mapLimit } = await import("../../src/services/mapLimit.ts");
  const failed = mapLimit([1, 2, 3], 2, async (item) => {
    if (item === 2) throw new Error("disk failure");
    return item;
  });
  return failed.then(() => false, () => true);
});
