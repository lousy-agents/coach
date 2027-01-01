import { report } from "../proof.ts";

await report(async () => {
  const { stepsFor } = await import("../../src/model/step.ts");
  return stepsFor("f", ["menu.md"])[2]?.done === false && stepsFor("f", ["sheet.txt"])[2]?.done === true;
});
