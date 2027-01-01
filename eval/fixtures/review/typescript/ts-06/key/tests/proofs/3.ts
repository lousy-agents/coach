import { mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { report } from "../proof.ts";

await report(async () => {
  const { detectTools } = await import("../../src/stores/projectFiles.ts");
  const folder = mkdtempSync(join(tmpdir(), "proof-"));
  writeFileSync(join(folder, "package.json"), "{ broken");
  return detectTools(folder).then(() => false, () => true);
});
