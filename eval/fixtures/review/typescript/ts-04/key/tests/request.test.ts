import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { test } from "node:test";

const program = resolve("src/commands/main.ts");
const office = (settings?: object) => {
  const cwd = mkdtempSync(join(tmpdir(), "request-"));
  writeFileSync(join(cwd, "closures.json"), JSON.stringify([
    { harbour: "NOOSL", from: "2026-12-01T10:00:00Z", reason: "ice" },
    { harbour: "NLRTM", from: "2026-11-02T06:00:00Z", reason: "storm" },
  ]));
  if (settings !== undefined) writeFileSync(join(cwd, "tidewater.json"), JSON.stringify(settings));
  return (...args: string[]) => ({ cwd, ...spawnSync(process.execPath, [program, ...args], { cwd, encoding: "utf8" }) });
};
const lines = (text: string) => text.trimEnd().split("\n");

test("without settings every harbour is shown in UTC", () => {
  assert.deepEqual(lines(office()("notice", "closures.json").stdout), [
    "Harbour office: NLRTM is closed from 2026-11-02 06:00 UTC (storm)",
    "Harbour office: NOOSL is closed from 2026-12-01 10:00 UTC (ice)",
  ]);
});

test("the file sets both, and the command line wins over it", () => {
  const run = office({ office: "Quay", harbour: "NLRTM", timeZone: "Europe/Amsterdam" });

  assert.deepEqual(lines(run("notice", "closures.json").stdout), ["Quay: NLRTM is closed from 2026-11-02 07:00 Europe/Amsterdam (storm)"]);
  assert.deepEqual(lines(run("notice", "--harbour", "NOOSL", "--time-zone", "America/New_York", "closures.json").stdout), ["Quay: NOOSL is closed from 2026-12-01 05:00 America/New_York (ice)"]);
  assert.equal(lines(run("notice", "--harbour", "*", "closures.json").stdout).length, 2);
});

test("a value that is not valid is refused by name", () => {
  const wrongFile = office({ timeZone: "" })("notice", "closures.json");
  assert.deepEqual([wrongFile.status, /timeZone/.test(wrongFile.stderr)], [1, true]);
  const wrongFlag = office()("notice", "--harbour", "oslo", "closures.json");
  assert.deepEqual([wrongFlag.status === 0, /harbour/.test(wrongFlag.stderr), wrongFlag.stdout], [false, true, ""]);
});

test("init writes the defaults once", () => {
  const run = office();
  const { cwd, status } = run("init");
  assert.equal(status, 0);
  assert.deepEqual(JSON.parse(readFileSync(join(cwd, "tidewater.json"), "utf8")), { office: "Harbour office", harbour: "*", timeZone: "UTC" });
  assert.equal(run("notice", "closures.json").status, 0);

  const kept = office({ office: "Quay" });
  assert.equal(kept("init").status, 0);
  assert.deepEqual(JSON.parse(readFileSync(join(kept("init").cwd, "tidewater.json"), "utf8")), { office: "Quay" });
});

test("a wrong call prints the settings", () => {
  const { status, stderr } = office()("notice");
  assert.deepEqual([status, /timeZone/.test(stderr)], [2, true]);
});
