import { report } from "../proof.ts";

await report(async () => {
  const { fillNode } = await import("../../src/model/fill.ts");
  try {
    fillNode({ "${a}": 1, "${b}": 2 }, { a: "same", b: "same" });
    return false;
  } catch {
    return true;
  }
});
