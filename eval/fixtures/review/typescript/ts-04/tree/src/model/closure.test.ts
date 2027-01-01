import assert from "node:assert/strict";
import { test } from "node:test";
import { parseClosures } from "./closure.ts";

test("a closure without a valid time is refused by its place in the list", () => {
  for (const from of ["soon", "2026-11-02T06:00:00", "2026-02-30T06:00:00Z"]) {
    assert.throws(() => parseClosures(JSON.stringify([{ harbour: "NLRTM", from, reason: "ice" }])), /closure 1 needs a time/);
  }
});
