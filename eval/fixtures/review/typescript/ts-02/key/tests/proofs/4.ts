import { mkdirSync, mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { report } from "../proof.ts";

await report(async () => {
  const { writeInFolder } = await import("../../src/stores/eventFolder.ts");
  const folder = mkdtempSync(join(tmpdir(), "proof-"));
  mkdirSync(join(folder, "menu.md"));
  return writeInFolder(folder, "menu.md", "soup").then(() => false, () => true);
});
