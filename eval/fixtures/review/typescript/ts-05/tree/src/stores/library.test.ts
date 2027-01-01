import assert from "node:assert/strict";
import { mkdtemp } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { readText, writeText } from "./library.ts";

test("a text is written in a new folder and read back", async () => {
  const path = join(await mkdtemp(join(tmpdir(), "library-")), "new/text.json");

  await writeText(path, "{}");

  assert.equal(await readText(path), "{}");
});
