import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { onceLooked } from "../rival.ts";
import { report } from "../proof.ts";

await report(async () => {
  const path = join(mkdtempSync(join(tmpdir(), "proof-")), "answer.json");
  writeFileSync(path, JSON.stringify({ at: Date.now(), editions: {} }));
  onceLooked(path, () => rmSync(path));
  const { savedAnswer } = await import("../../src/stores/answers.ts");
  return savedAnswer(path).then(() => true, () => false);
});
