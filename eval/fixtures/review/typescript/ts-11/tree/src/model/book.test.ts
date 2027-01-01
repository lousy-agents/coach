import assert from "node:assert/strict";
import { test } from "node:test";
import { parseBooks } from "./book.ts";

test("a book without an edition is refused by its place", () => {
  assert.throws(() => parseBooks('[{"title":"A","edition":"1.0"},{"title":"B"}]'), /book 2/);
});
