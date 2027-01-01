import { mkdirSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { onceLooked } from "../rival.ts";
import { report } from "../proof.ts";

await report(async () => {
  const folder = mkdtempSync(join(tmpdir(), "proof-"));
  const target = join(folder, "merged", "a.json");
  mkdirSync(join(folder, "merged"));
  writeFileSync(join(folder, "a.json"), "mine");
  let rivalCame = false;
  onceLooked(target, () => {
    writeFileSync(target, "rival");
    rivalCame = true;
  });
  const { setAside } = await import("../../src/stores/inbox.ts");
  await setAside([join(folder, "a.json")]).catch(() => {});
  return readFileSync(target, "utf8") === (rivalCame ? "rival" : "mine");
});
