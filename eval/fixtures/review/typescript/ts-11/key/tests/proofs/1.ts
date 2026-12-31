import { report } from "../proof.ts";

await report(async () => {
  const { newest } = await import("../../src/model/edition.ts");
  const editions = ["3.0", "1.0", "2.0"];
  if (newest(editions) !== "3.0") throw new Error("the newest edition is wrong");
  return editions.join() === "3.0,1.0,2.0";
});
