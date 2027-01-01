import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, readdirSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { test } from "node:test";

const port = (lists: Record<string, unknown>) => {
  const folder = mkdtempSync(join(tmpdir(), "request-"));
  for (const [name, list] of Object.entries(lists)) writeFileSync(join(folder, name), JSON.stringify(list));
  return folder;
};
const merge = (folder: string) => spawnSync(process.execPath, [resolve("src/commands/main.ts"), "merge", folder], { encoding: "utf8" });
const aurora = { ship: "Aurora", items: [{ code: "0901.21", goods: "coffee", tonnes: 12.5 }, { code: "0805.10", goods: "oranges", tonnes: 3 }] };
const borealis = { ship: "Borealis", items: [{ code: "0901.21", goods: "roast", tonnes: 2 }] };

test("the overview has a line for each kind of goods, and the lists move", () => {
  const folder = port({ "1.json": aurora, "2.json": borealis });

  const { status, stdout } = merge(folder);

  assert.equal(status, 0);
  assert.deepEqual(stdout.trimEnd().split("\n"), ["0805.10 oranges 3.000 t (Aurora)", "0901.21 coffee 14.500 t (Aurora, Borealis)"]);
  assert.deepEqual(readdirSync(folder), ["merged"]);
  assert.deepEqual(readdirSync(join(folder, "merged")).sort(), ["1.json", "2.json"]);

  const again = merge(folder);
  assert.equal(again.status, 0);
  assert.doesNotMatch(again.stdout, / t \(/);
});

test("a list whose name is taken stops the merge", () => {
  const folder = port({ "1.json": aurora, "2.json": borealis });
  mkdirSync(join(folder, "merged"));
  writeFileSync(join(folder, "merged/2.json"), "");

  const { status, stdout } = merge(folder);

  assert.deepEqual([status, stdout], [1, ""]);
  assert.deepEqual(readdirSync(folder).sort(), ["1.json", "2.json", "merged"]);
});

test("a folder that is not there is an error", () => {
  const { status, stdout, stderr } = merge("/no/such/folder");

  assert.deepEqual([status, stdout, stderr !== ""], [1, "", true]);
});
