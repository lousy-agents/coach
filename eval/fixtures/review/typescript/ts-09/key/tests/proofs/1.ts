import { report } from "../proof.ts";

await report(async () => {
  const { totals } = await import("../../src/model/totals.ts");
  const items = [1, 2].map((tonnes) => ({ code: "1", goods: "tea", tonnes }));
  const [total] = totals([{ ship: "A", items }]);
  if (total?.tonnes !== 3) throw new Error("the goods are not added up");
  return items[0]?.tonnes === 1 && !("ships" in items[0]);
});
