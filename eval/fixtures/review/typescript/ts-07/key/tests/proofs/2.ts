import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { rivalAfterChecks } from "../rival.ts";
import { report } from "../proof.ts";

await report(async () => {
  const folder = mkdtempSync(join(tmpdir(), "proof-"));
  rivalAfterChecks(join(folder, ".checking"));
  const { inTurn } = await import("../../src/stores/turn.ts");
  let together = false;
  const { existsSync } = await import("node:fs");
  await inTurn(folder, async () => {
    together = existsSync(join(folder, "rival-was-first"));
  }).catch(() => {});
  return !together;
});
