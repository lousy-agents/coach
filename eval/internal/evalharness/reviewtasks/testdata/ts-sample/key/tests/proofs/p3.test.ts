import assert from "node:assert/strict";
import { test } from "node:test";
import { total } from "../../src/service/total.ts";

test("total reports an unknown parcel", async () => {
  await assert.rejects(total(["p-1", "missing"]));
});
