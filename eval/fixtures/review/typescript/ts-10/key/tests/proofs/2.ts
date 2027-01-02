import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { onceLooked } from "../rival.ts";
import { report } from "../proof.ts";

await report(async () => {
  const marker = join(mkdtempSync(join(tmpdir(), "proof-")), ".quiet");
  writeFileSync(marker, "");
  onceLooked(marker, () => rmSync(marker));
  const { endQuiet } = await import("../../src/stores/harbour.ts");
  return endQuiet(join(marker, "..")).then(() => true, () => false);
});
