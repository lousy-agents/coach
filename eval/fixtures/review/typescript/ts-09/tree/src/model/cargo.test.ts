import assert from "node:assert/strict";
import { test } from "node:test";
import { itemLine, parseCargoList } from "./cargo.ts";

test("a list is read and an item is written", () => {
  const { items } = parseCargoList('{"ship":"Aurora","items":[{"code":"0901.21","goods":"coffee","tonnes":12.5}]}');

  assert.deepEqual(items.map(itemLine), ["0901.21 coffee 12.500 t"]);
});

test("an item without a weight is refused", () => {
  assert.throws(() => parseCargoList('{"ship":"Aurora","items":[{"code":"0901.21","goods":"coffee"}]}'), /0901.21 of Aurora/);
});
