import assert from "node:assert/strict";
import { test } from "node:test";
import { heaviest } from "../../src/service/heaviest.ts";

test("heaviest leaves its argument alone", () => {
  const weights = [1, 3, 2];
  assert.equal(heaviest(weights), 3);
  assert.deepEqual(weights, [1, 3, 2]);
});
