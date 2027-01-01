import { report } from "../proof.ts";

await report(async () => {
  const { inReadingOrder } = await import("../../src/services/readingOrder.ts");
  const at = (line: number) => ({ file: "f", line, rule: "r", severity: "error" as const, message: "" });
  const given = [at(3), at(1)];
  inReadingOrder(given);
  return given[0]?.line === 3;
});
