import assert from "node:assert/strict";
import { test } from "node:test";
import { show } from "../src/api/api.ts";

test("show gives the line", async () => {
  assert.equal(await show("p-1"), "p-1 7kg");
});
