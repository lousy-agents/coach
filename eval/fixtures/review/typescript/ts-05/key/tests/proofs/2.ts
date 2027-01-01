import { mkdtempSync, readdirSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { report } from "../proof.ts";

await report(async () => {
  const { addDocument } = await import("../../src/stores/library.ts");
  const folder = mkdtempSync(join(tmpdir(), "proof-"));
  await Promise.all(["a", "b", "c", "d"].map((text) => addDocument(folder, text)));
  return readdirSync(folder).length === 4;
});
