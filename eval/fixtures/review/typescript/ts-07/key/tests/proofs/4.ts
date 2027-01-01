import { report } from "../proof.ts";

await report(async () => {
  const { parseRecord } = await import("../../src/model/parseRecord.ts");
  const refused = [85, -1].map((viability) => {
    try {
      parseRecord(JSON.stringify({ species: "a", origin: "b", viability }));
      return false;
    } catch {
      return true;
    }
  });
  return refused.every(Boolean);
});
