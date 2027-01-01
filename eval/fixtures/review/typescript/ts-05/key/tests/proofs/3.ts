import { report } from "../proof.ts";

await report(async () => {
  const { fillText } = await import("../../src/model/fill.ts");
  const { value, missing } = fillText("[${a}]", { a: "" });
  return value === "[]" && missing.length === 0;
});
