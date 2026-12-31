import assert from "node:assert/strict";
import { test } from "node:test";
import { parseClosures } from "./closure.ts";

test("a closure without a valid time is refused by its place in the list", () => {
  assert.throws(() => parseClosures('[{"harbour":"NLRTM","from":"soon","reason":"ice"}]'), /closure 1 needs a time/);
});
