import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { existsSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { test } from "node:test";

const marina = (settings?: object) => {
  const folder = mkdtempSync(join(tmpdir(), "request-"));
  writeFileSync(join(folder, "readings.json"), JSON.stringify([{ place: "marina", view: 50, water: 1 }, { place: "lock", wind: 30 }]));
  if (settings) writeFileSync(join(folder, "foghorn.json"), JSON.stringify(settings));
  return folder;
};
const foghorn = (...args: string[]) => {
  const { status, stdout, stderr } = spawnSync(process.execPath, [resolve("src/commands/main.ts"), ...args], { encoding: "utf8" });
  return { status, stderr, lines: stdout.split("\n").filter(Boolean) };
};

test("without settings the levels are those of the rules, and alarms are kept", () => {
  const folder = marina();

  const { status, lines } = foghorn("report", folder);

  assert.deepEqual([status, lines], [1, ["alarm fog/dense marina: 50 m", "notice tide/low marina: 1 m", "alarm wind/gale lock: 30 m/s"]]);
  const kept = readFileSync(join(folder, "alarms.log"), "utf8");
  assert.match(kept, /fog\/dense.*marina/);
  assert.match(kept, /wind\/gale.*lock/);
  assert.equal(kept.trimEnd().split("\n").length, 2);
});

test("settings change the levels and the status", () => {
  const folder = marina({ levels: { "fog/dense": "notice", "tide/low": "off", "wind/gale": "notice" } });

  assert.deepEqual(foghorn("report", folder), { status: 0, stderr: "", lines: ["notice fog/dense marina: 50 m", "notice wind/gale lock: 30 m/s"] });
});

test("a wrong level stops the report", () => {
  const { status, stderr, lines } = foghorn("report", marina({ levels: { "tide/low": "loud" } }));

  assert.deepEqual([status, lines], [1, []]);
  assert.match(stderr, /tide\/low/);
});

test("resume ends the quiet, and can be repeated", () => {
  const folder = marina();
  writeFileSync(join(folder, ".quiet"), "");
  assert.deepEqual(foghorn("report", folder).lines, []);

  const [first, second] = [foghorn("resume", folder), foghorn("resume", folder)];

  assert.deepEqual([first.status, second.status, existsSync(join(folder, ".quiet"))], [0, 0, false]);
  assert.notDeepEqual(first.lines, second.lines);
  assert.equal(foghorn("report", folder).lines.length, 3);
});
