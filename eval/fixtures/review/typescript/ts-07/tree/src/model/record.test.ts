import assert from "node:assert/strict";
import { test } from "node:test";
import { checkRecord } from "./record.ts";

test("a record can break both rules", () => {
  const findings = checkRecord("beet.json", { species: "Beta vulgaris", origin: " ", viability: 0.2 });

  assert.deepEqual(findings.map(({ rule }) => rule), ["record/no-origin", "record/old"]);
});
