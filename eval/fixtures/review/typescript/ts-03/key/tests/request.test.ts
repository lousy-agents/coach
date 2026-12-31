import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { chmodSync, mkdirSync, mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { test } from "node:test";

const program = resolve("src/commands/main.ts");
const cwd = mkdtempSync(join(tmpdir(), "request-"));
for (const file of ["one/B.trail.md", "one/a.trail.md", "one/plain.md", "one/drafts/x.trail.md", "one/deep/drafts/y.trail.md", "one/deep/c.trail.md", "two/z.trail.md"]) {
  mkdirSync(dirname(join(cwd, file)), { recursive: true });
  writeFileSync(join(cwd, file), "# note\n");
}
const find = (...args: string[]) => {
  const { status, stdout, stderr } = spawnSync(process.execPath, [program, "find", ...args], { cwd, encoding: "utf8" });
  return { status, notes: stdout.split("\n").filter((line) => line !== ""), stderr };
};

test("skipped folders are not entered at any depth, and the order is fixed", () => {
  assert.deepEqual(find("--skip", "drafts", "two", "one"), { status: 0, notes: ["one/B.trail.md", "one/a.trail.md", "one/deep/c.trail.md", "two/z.trail.md"], stderr: "" });
});

test("a walk that needs exactly the limit is complete", () => {
  // one holds five entries, deep two, each drafts one, and two holds one.
  assert.deepEqual([find("--max-entries", "10", "one", "two").status, find("--max-entries", "10", "one", "two").notes.length], [0, 6]);
});

test("a walk over the limit keeps what it found and says that it stopped", () => {
  const { status, stderr } = find("--max-entries", "9", "one", "two");

  assert.equal(status, 1);
  assert.match(stderr, /stopped after 9 entries/);
  const first = find("--max-entries", "1", "two", "one");
  assert.deepEqual([first.status, first.notes], [1, ["two/z.trail.md"]]);
});

test("a value that is not valid is a wrong call", () => {
  for (const args of [["--max-entries", "0"], ["--max-entries", "many"], ["--max-entries", "100001"], ["--skip", ""]]) {
    assert.equal(find(...args, "one").status, 2, args.join(" "));
  }
});

test("a folder that cannot be listed is named and the rest is searched", { skip: process.getuid?.() === 0 }, () => {
  mkdirSync(join(cwd, "three/locked"), { recursive: true });
  writeFileSync(join(cwd, "three/open.trail.md"), "");
  chmodSync(join(cwd, "three/locked"), 0);

  const { status, notes, stderr } = find("three");

  assert.deepEqual([status, notes], [1, ["three/open.trail.md"]]);
  assert.match(stderr, /could not read three\/locked/);
});
