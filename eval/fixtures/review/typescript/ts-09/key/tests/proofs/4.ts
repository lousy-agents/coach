import { mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { report } from "../proof.ts";

await report(async () => {
  const { arrivals } = await import("../../src/stores/inbox.ts");
  const folder = mkdtempSync(join(tmpdir(), "proof-"));
  writeFileSync(join(folder, "a.json"), "{ cut off");
  return arrivals(folder).then(() => false, () => true);
});
