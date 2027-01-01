import { mkdirSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { report } from "../proof.ts";

process.on("unhandledRejection", () => {});

await report(async () => {
  const { saveKit } = await import("../../src/stores/kitFile.ts");
  const folder = mkdtempSync(join(tmpdir(), "proof-"));
  writeFileSync(join(folder, "kit.json"), "old");
  mkdirSync(join(folder, "kit.json.bak"));
  const refused = await saveKit(folder, { tools: [] }).then(() => false, () => true);
  return refused && readFileSync(join(folder, "kit.json"), "utf8") === "old";
});
