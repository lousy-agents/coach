import assert from "node:assert/strict";
import { mkdir, mkdtemp, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { findNotes } from "./findNotes.ts";

test("notes are found at any depth, and other files are not", async () => {
  const root = await mkdtemp(join(tmpdir(), "trail-"));
  await mkdir(join(root, "north/ridge"), { recursive: true });
  await writeFile(join(root, "north/ridge/pass.trail.md"), "# Pass\n");
  await writeFile(join(root, "north/packing.md"), "rope\n");

  assert.deepEqual(await findNotes(root), [join(root, "north/ridge/pass.trail.md")]);
});
