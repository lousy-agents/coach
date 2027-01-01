import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, readdirSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { test } from "node:test";

const good = JSON.stringify({ species: "Beta vulgaris", origin: "Leiden", viability: 0.9 });
const seeds = (files: Record<string, string>) => {
  const folder = mkdtempSync(join(tmpdir(), "request-"));
  for (const [name, text] of Object.entries(files)) writeFileSync(join(folder, name), text);
  return folder;
};
const check = (folder: string) => {
  const { status, stdout, stderr } = spawnSync(process.execPath, [resolve("src/commands/main.ts"), "check", folder], { encoding: "utf8" });
  return { status, stderr, lines: stdout.trimEnd().split("\n") };
};

test("files that cannot be read are findings between the others", () => {
  const folder = seeds({ "a.json": "x".repeat(70_000), "b.json": good.replace("Leiden", ""), "c.json": "{", "d.json": good, "notes.txt": "" });
  mkdirSync(join(folder, "e.json"));

  const { status, lines } = check(folder);

  assert.equal(status, 1);
  assert.deepEqual(lines.map((line) => line.split(" ").slice(0, 2).join(" ")), [
    "a.json record/unreadable",
    "b.json record/no-origin",
    "c.json record/unreadable",
    "e.json record/unreadable",
    "5 records,",
  ]);
  assert.match(lines[0] ?? "", /64 KiB/);
  assert.match(lines[4] ?? "", /4 findings/);
});

test("many good records give a clean summary, and nothing is left behind", () => {
  const folder = seeds(Object.fromEntries(Array.from({ length: 30 }, (_, index) => [`s${index}.json`, good])));

  assert.deepEqual(check(folder), { status: 0, stderr: "", lines: ["30 records, 0 findings"] });
  assert.equal(readdirSync(folder).length, 30);
});

test("a folder that is not there ends the check", () => {
  const { status, stderr, lines } = check("/no/such/folder");

  assert.deepEqual([status, lines], [1, [""]]);
  assert.match(stderr, /\/no\/such\/folder/);
});
