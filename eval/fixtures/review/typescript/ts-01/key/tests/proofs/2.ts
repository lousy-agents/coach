import { mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { report } from "../proof.ts";

await report(async () => {
  const { saveReport } = await import("../../src/stores/reportFile.ts");
  const path = join(mkdtempSync(join(tmpdir(), "proof-")), "report");
  const render = () => {
    writeFileSync(path, "theirs");
    return "mine";
  };
  await saveReport(path, render, false).catch(() => {});
  return readFileSync(path, "utf8") === "theirs";
});
