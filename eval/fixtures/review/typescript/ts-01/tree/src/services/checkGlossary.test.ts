import assert from "node:assert/strict";
import { test } from "node:test";
import { checkGlossary } from "./checkGlossary.ts";

const rules = (text: string) => checkGlossary("g.txt", text).map(({ line, rule }) => `${line} ${rule}`);

test("a glossary without problems gives no findings", () => {
  assert.deepEqual(rules("# tools\n\nawl: makes holes\nadze: shapes wood\n"), []);
});

test("a term without a definition is reported", () => {
  assert.deepEqual(rules("awl\nadze:\n"), ["1 entry/no-definition", "2 entry/no-definition"]);
});

test("a second definition is reported whatever its case", () => {
  assert.deepEqual(rules("awl: a\nAWL: b\n"), ["2 entry/duplicate"]);
});
