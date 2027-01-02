import assert from "node:assert/strict";
import { test } from "node:test";
import { find } from "./service.ts";

test("find gives the parcel", async () => {
  assert.equal((await find("p-1")).weight, 7);
});
