import assert from "node:assert/strict";
import { test } from "node:test";
import { folderName, menuText, parseEvent } from "./event.ts";

test("a folder is named after the title", () => {
  assert.equal(folderName("  Harvest Supper, No. 4! "), "harvest-supper-no-4");
});

test("the menu has one open line per dish", () => {
  assert.equal(menuText({ title: "Supper", date: "2026-10-03", dishes: ["soup"] }), "# Supper\n\n2026-10-03\n\n- [ ] soup\n");
});

test("an event without a usable title is refused", () => {
  assert.throws(() => parseEvent('{"title":"!!","date":"2026-10-03","dishes":[]}'), /title/);
});
