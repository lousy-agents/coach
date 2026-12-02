import assert from "node:assert/strict";
import { chmodSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { describe, test } from "node:test";

import { spawnAndCollect } from "./__tests__/project-sidecar-harness.js";

/** A killed process nobody has waited for stays a zombie that `kill(pid, 0)` still finds: where /proc says so, it has ended. */
function isRunning(pid: number): boolean {
  try {
    process.kill(pid, 0);
  } catch {
    return false;
  }
  try {
    const afterCommand = readFileSync(`/proc/${pid}/stat`, "utf8").split(")").pop() ?? "";
    return afterCommand.trim().split(" ")[0] !== "Z";
  } catch {
    return true;
  }
}

async function goneWithin(pid: number, milliseconds: number): Promise<boolean> {
  const deadline = Date.now() + milliseconds;
  while (Date.now() < deadline) {
    if (!isRunning(pid)) return true;
    await new Promise((resolve) => setTimeout(resolve, 50));
  }
  return !isRunning(pid);
}

describe("the sidecar spawn harness (#1154)", { concurrency: false }, () => {
  test("a sidecar that hangs past the budget fails the row and leaves no process of its own tree running", { timeout: 20_000 }, async () => {
    const dir = mkdtempSync(join(tmpdir(), "sidecar-harness-"));
    const pidFile = join(dir, "descendant.pid");
    const fakeSidecar = join(dir, "hang.sh");
    writeFileSync(fakeSidecar, `#!/bin/sh\nsleep 120 &\necho $! > '${pidFile}'\nsleep 120\n`);
    chmodSync(fakeSidecar, 0o755);

    const started = Date.now();
    await assert.rejects(
      spawnAndCollect(fakeSidecar, { version: 1, op: "analyze_project", id: 1, roots: ["."], files: [] }, undefined, [], 500),
      /did not exit within the test budget/,
    );
    assert.ok(Date.now() - started < 5_000, "the row fails at its budget, it does not wait for the descendant");

    const descendant = Number(readFileSync(pidFile, "utf8").trim());
    assert.ok(await goneWithin(descendant, 3_000), `descendant ${descendant} of the hung sidecar is still running`);
  });
});
