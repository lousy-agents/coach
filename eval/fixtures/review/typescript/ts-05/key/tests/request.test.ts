import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { existsSync, mkdtempSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { test } from "node:test";

const program = resolve("src/commands/main.ts");
const cwd = mkdtempSync(join(tmpdir(), "request-"));
const file = (name: string, value: unknown) => writeFileSync(join(cwd, name), JSON.stringify(value));
file("card.json", { "${lang}": "Dear ${who}", from: "${sender}", raw: "$${who}", list: ["${year}"] });
file("mia.json", { who: "Mia", lang: "en" });
file("own.json", { who: "Mia", lang: "en", sender: "Leo", year: "1999" });
file("few.json", { sender: "Leo" });
const press = (...args: string[]) => spawnSync(process.execPath, [program, ...args], { cwd, encoding: "utf8" });

test("build and preview give the same document", () => {
  const { status, stdout } = press("build", "card.json", "own.json", "same");

  assert.equal(status, 0);
  const built = JSON.parse(readFileSync(resolve(cwd, stdout.trim()), "utf8"));
  assert.deepEqual(built, { en: "Dear Mia", from: "Leo", raw: "${who}", list: ["1999"] });
  assert.deepEqual(JSON.parse(press("preview", "card.json", "own.json").stdout), built);
});

test("the values that are always there are used", () => {
  const { from, list } = JSON.parse(press("preview", "card.json", "mia.json").stdout);

  assert.equal(from, "The Print Room");
  assert.match(list[0], /^20\d\d$/);
});

test("each build adds a document", () => {
  press("build", "card.json", "mia.json", "many");
  press("build", "card.json", "own.json", "many");

  assert.deepEqual(readdirSync(join(cwd, "many")).sort(), ["document-1.json", "document-2.json"]);
  assert.equal(JSON.parse(readFileSync(join(cwd, "many/document-1.json"), "utf8")).from, "The Print Room");
});

test("missing values are all named, and nothing is written", () => {
  const { status, stderr } = press("build", "card.json", "few.json", "none");

  assert.equal(status, 1);
  assert.match(stderr, /lang/);
  assert.match(stderr, /who/);
  assert.equal(existsSync(join(cwd, "none/document-1.json")), false);
  assert.equal(press("preview", "card.json", "few.json").status, 1);
});
