import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { test } from "node:test";

const cwd = mkdtempSync(join(tmpdir(), "request-"));
const program = resolve("src/commands/main.ts");
const check = (...args: string[]) => spawnSync(process.execPath, [program, "check", ...args], { cwd, encoding: "utf8" });
writeFileSync(join(cwd, "b.txt"), "gouge\n");
writeFileSync(join(cwd, "a.txt"), `rasp: rough file\nrasp: again\n${"x".repeat(41)}: long\n`);
writeFileSync(join(cwd, "fine.txt"), "vise: holds work\n");
const places = (findings: { file: string; line: number; rule: string }[]) => findings.map(({ file, line, rule }) => `${file}:${line} ${rule}`);
const expected = ["a.txt:2 entry/duplicate", "a.txt:3 entry/long-term", "b.txt:1 entry/no-definition"];

test("json is one ordered list on standard output", () => {
  const { status, stdout } = check("--format", "json", "b.txt", "a.txt");

  assert.equal(status, 1);
  assert.deepEqual(places(JSON.parse(stdout)), expected);
});

test("lines is one object per line, and nothing without findings", () => {
  const { stdout } = check("--format", "lines", "b.txt", "a.txt");

  assert.deepEqual(places(stdout.trimEnd().split("\n").map((line) => JSON.parse(line))), expected);
  assert.deepEqual([check("--format", "lines", "fine.txt").stdout, check("--format", "json", "fine.txt").stdout.trim()], ["", "[]"]);
});

test("text stays the default and is ordered too", () => {
  assert.deepEqual(check("b.txt", "a.txt").stdout.trimEnd().split("\n").map((line) => line.split(" ")[0]), ["a.txt:2", "a.txt:3", "b.txt:1"]);
});

test("--out writes the report, and replaces a file only with --force", () => {
  const out = join(cwd, "report.json");

  assert.equal(check("--format", "json", "--out", "report.json", "a.txt").stdout, "");
  assert.equal(JSON.parse(readFileSync(out, "utf8")).length, 2);
  assert.equal(check("--format", "json", "--out", "report.json", "fine.txt").status, 1);
  assert.equal(JSON.parse(readFileSync(out, "utf8")).length, 2);
  assert.equal(check("--format", "json", "--out", "report.json", "--force", "fine.txt").status, 0);
  assert.deepEqual(JSON.parse(readFileSync(out, "utf8")), []);
});

test("a muted rule is out of the report and of the exit status", () => {
  writeFileSync(join(cwd, ".spellbinder-mute"), "entry/no-definition\n");
  const { status, stdout } = check("--format", "json", "b.txt");
  rmSync(join(cwd, ".spellbinder-mute"));

  assert.deepEqual([status, JSON.parse(stdout)], [0, []]);
});

test("an unknown format is a wrong call", () => {
  assert.equal(check("--format", "xml", "a.txt").status, 2);
});
