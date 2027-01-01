import assert from "node:assert/strict";
import { test } from "node:test";
import { alertsFor } from "./alert.ts";

test("a place can break several rules", () => {
  const alerts = alertsFor([{ place: "north pier", view: 200, wind: 17.2, water: 1 }]);

  assert.deepEqual(alerts, [
    { rule: "wind/gale", level: "alarm", text: "north pier: 17.2 m/s" },
    { rule: "tide/low", level: "notice", text: "north pier: 1 m" },
  ]);
});
