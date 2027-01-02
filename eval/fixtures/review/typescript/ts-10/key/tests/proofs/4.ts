import { mkdirSync, mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { report } from "../proof.ts";

process.on("unhandledRejection", () => {});

await report(async () => {
  const { keepAlarms } = await import("../../src/stores/harbour.ts");
  const folder = mkdtempSync(join(tmpdir(), "proof-"));
  mkdirSync(join(folder, "alarms.log"));
  return keepAlarms(folder, ["wind/gale lock"]).then(() => false, () => true);
});
