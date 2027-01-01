import assert from "node:assert/strict";
import { test } from "node:test";
import { fromToolVersions } from "./tool.ts";

test("comments and empty lines are passed over", () => {
  assert.deepEqual(fromToolVersions("# ours\nnode 24.1.0 # web\n\ngo 1.26\n"), [
    { name: "node", version: "24.1.0" },
    { name: "go", version: "1.26" },
  ]);
});
