import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { report } from "../proof.ts";

await report(async () => {
  const { makeFolder } = await import("../../src/stores/eventFolder.ts");
  const folder = join(mkdtempSync(join(tmpdir(), "proof-")), "event");
  const claims = await Promise.allSettled(Array.from({ length: 4 }, () => makeFolder(folder)));
  return claims.filter((claim) => claim.status === "fulfilled").length === 1;
});
