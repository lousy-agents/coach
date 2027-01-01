import assert from "node:assert/strict";
import { mkdtemp, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { run } from "./run.ts";

test("rooms prints each room once", async () => {
  const path = join(await mkdtemp(join(tmpdir(), "boxwise-")), "plan.json");
  await writeFile(path, JSON.stringify({ name: "Elm", boxes: ["hall", "attic", "hall"].map((room, index) => ({ id: `b${index}`, room, action: "move", items: 1 })) }));
  const lines: string[] = [];

  const status = await run(["rooms", path], { out: (line) => lines.push(line), err: (line) => lines.push(line) });

  assert.equal(status, 0);
  assert.deepEqual(lines, ["hall", "attic"]);
});
