import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { report } from "../proof.ts";

await report(async () => {
  const { readMutedRules } = await import("../../src/stores/mutedRules.ts");
  const directory = mkdtempSync(join(tmpdir(), "proof-"));
  return readMutedRules(directory).then(() => false, () => true);
});
