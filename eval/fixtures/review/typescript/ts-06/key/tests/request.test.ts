import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { existsSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { test } from "node:test";

const project = (files: Record<string, string>) => {
  const folder = mkdtempSync(join(tmpdir(), "request-"));
  for (const [name, text] of Object.entries(files)) writeFileSync(join(folder, name), text);
  return folder;
};
const sync = (folder: string) => spawnSync(process.execPath, [resolve("src/commands/main.ts"), "sync", folder], { encoding: "utf8" });
const kit = '{ "team": "harbour", "tools": [{ "version": "20", "name": "Node", "why": "web" }], "since": 2019 }';

test("missing tools from both files go last, and the rest stays", () => {
  const folder = project({ "kit.json": kit, ".tool-versions": "node 24\ngo 1.26\n", "package.json": '{"engines":{"pnpm":"11"}}' });

  const { status, stdout } = sync(folder);

  assert.equal(status, 0);
  assert.equal(stdout.trimEnd().split("\n").length, 1);
  const text = readFileSync(join(folder, "kit.json"), "utf8");
  assert.deepEqual(JSON.parse(text), {
    team: "harbour",
    tools: [{ version: "20", name: "Node", why: "web" }, { name: "go", version: "1.26" }, { name: "pnpm", version: "11" }],
    since: 2019,
  });
  assert.deepEqual(Object.keys(JSON.parse(text)), ["team", "tools", "since"]);
});

test("nothing is written when nothing is missing", () => {
  const folder = project({ "kit.json": kit, ".tool-versions": "node 24\n" });

  assert.equal(sync(folder).status, 0);
  assert.equal(readFileSync(join(folder, "kit.json"), "utf8"), kit);
  assert.equal(existsSync(join(folder, "kit.json.bak")), false);
});

test("a kit that is not valid is left alone", () => {
  const folder = project({ "kit.json": '{"tools":[{}]}', ".tool-versions": "node 24\n" });

  const { status, stderr } = sync(folder);

  assert.equal(status, 1);
  assert.match(stderr, /kit\.json/);
  assert.equal(readFileSync(join(folder, "kit.json"), "utf8"), '{"tools":[{}]}');
});
