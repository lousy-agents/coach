import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";

const directory = mkdtempSync(join(tmpdir(), "request-"));
const plan = join(directory, "plan.json");
writeFileSync(plan, JSON.stringify({
  name: "Mill Lane",
  boxes: [
    { id: "1", room: "study", action: "move", items: 4 },
    { id: "2", room: "attic", action: "donate", items: 20 },
    { id: "3", room: "study", action: "store", items: 7 },
    { id: "4", room: "porch", action: "leave", items: 90 },
  ],
}));
const boxwise = (...args: string[]) => spawnSync(process.execPath, ["src/commands/main.ts", ...args], { encoding: "utf8" });

test("summary prints the title, the actions and the rooms", () => {
  const { status, stdout } = boxwise("summary", plan);

  assert.equal(status, 0);
  assert.deepEqual(stdout.trimEnd().split("\n"), [
    "Mill Lane (4 boxes)", "move: 1", "store: 1", "donate: 1", "leave: 1", "  attic: 20 items in 1", "  study: 11 items in 2",
  ]);
});

test("--history adds one line per run", () => {
  const history = join(directory, "history.tsv");

  assert.equal(boxwise("summary", plan, "--history", history).status, 0);
  assert.equal(boxwise("summary", plan, "--history", history).status, 0);

  const lines = readFileSync(history, "utf8").trimEnd().split("\n");
  assert.equal(lines.length, 2);
  assert.match(lines[0] ?? "", /\tMill Lane\t4$/);
});

test("a history file that cannot be written fails the command", () => {
  assert.equal(boxwise("summary", plan, "--history", join(directory, "none", "history.tsv")).status, 1);
});

test("rooms still works", () => {
  assert.deepEqual(boxwise("rooms", plan).stdout.trimEnd().split("\n"), ["study", "attic", "porch"]);
});
