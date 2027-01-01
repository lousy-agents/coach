import assert from "node:assert/strict";
import { test } from "node:test";
import { parsePlan, PlanError } from "./plan.ts";

test("a plan is read with its boxes", () => {
  const plan = parsePlan('{"name":"Elm","boxes":[{"id":"b1","room":"hall","action":"store","items":3}]}');

  assert.deepEqual(plan, { name: "Elm", boxes: [{ id: "b1", room: "hall", action: "store", items: 3 }] });
});

test("an unknown action is refused by the box's id", () => {
  assert.throws(() => parsePlan('{"name":"Elm","boxes":[{"id":"b7","room":"hall","action":"burn","items":3}]}'), (error: unknown) => error instanceof PlanError && error.message.includes("b7"));
});
