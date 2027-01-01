import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { test } from "node:test";

const write = (signs: unknown, prepare = (_folder: string) => {}) => {
  const trail = mkdtempSync(join(tmpdir(), "request-"));
  const folder = join(trail, "out");
  writeFileSync(join(trail, "signs.json"), JSON.stringify(signs));
  prepare(folder);
  const run = spawnSync(process.execPath, [resolve("src/commands/main.ts"), "write", join(trail, "signs.json"), folder], { encoding: "utf8" });
  return { ...run, trail, folder };
};
const signs = [
  { post: 7, to: "Lighthouse", km: 11.04, way: "right" },
  { post: 7, to: " Old  Mill", km: 2.5, way: "Left" },
  { post: 8, to: "Harbour", km: 4, way: "ahead" },
];

test("signs are tidied and hang nearest first", () => {
  const { status, folder } = write(signs);

  assert.equal(status, 0);
  assert.deepEqual(readdirSync(folder).sort(), ["post-7.txt", "post-8.txt"]);
  assert.equal(readFileSync(join(folder, "post-7.txt"), "utf8"), "< Old Mill 2.5 km\n> Lighthouse 11 km\n");
});

test("every mistake is printed, and nothing is written", () => {
  const { status, stderr, folder } = write([signs[0], { ...signs[1], to: "" }, { ...signs[2], km: -1, way: "up" }]);

  assert.equal(status, 1);
  assert.match(stderr, /^sign 2: needs a place$/m);
  assert.equal(stderr.match(/^sign 3: /gm)?.length, 2);
  assert.equal(existsSync(folder), false);
});

test("an empty folder is used, and one with something in it is not", () => {
  assert.equal(write(signs, (folder) => mkdirSync(folder)).status, 0);

  const { status, folder, trail } = write(signs, (used) => {
    mkdirSync(used);
    writeFileSync(join(used, "post-1.txt"), "old");
  });

  assert.equal(status, 1);
  assert.deepEqual(readdirSync(folder), ["post-1.txt"]);
  assert.deepEqual(readdirSync(trail).sort(), ["out", "signs.json"]);
});
