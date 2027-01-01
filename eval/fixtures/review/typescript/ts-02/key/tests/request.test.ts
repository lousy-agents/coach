import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { existsSync, mkdirSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import type { AddressInfo } from "node:net";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { after, before, test } from "node:test";

const program = resolve("src/commands/main.ts");
let opened = 0;
const server = createServer((request, response) => {
  opened += 1;
  request.resume();
  response.setHeader("content-type", "application/json");
  response.end(JSON.stringify({ id: `sheet-${opened}` }));
});
let host = "";
before(async () => {
  await new Promise<void>((done) => server.listen(0, "127.0.0.1", done));
  host = `127.0.0.1:${(server.address() as AddressInfo).port}`;
});
after(() => server.close());

const newDirectory = () => {
  const cwd = mkdtempSync(join(tmpdir(), "request-"));
  writeFileSync(join(cwd, "event.json"), JSON.stringify({ title: "Spring Lunch", date: "2027-04-11", dishes: ["pie", "salad"] }));
  return cwd;
};
const potluck = (cwd: string, ...args: string[]) =>
  new Promise<{ status: number | null; lines: string[] }>((done) => {
    const child = spawn(process.execPath, [program, "setup", ...args], { cwd, env: { ...process.env, POTLUCK_SHEETS: `http://${host}` } });
    let text = "";
    child.stdout.on("data", (chunk) => { text += chunk; });
    child.on("close", (status) => done({ status, lines: text.split("\n").filter((line) => line !== "") }));
  });

test("a dry run prints the steps and changes nothing", async () => {
  const cwd = newDirectory();
  const before = opened;

  const { status, lines } = await potluck(cwd, "--dry-run", "event.json");

  assert.deepEqual([status, lines], [0, ["would make spring-lunch", "would write spring-lunch/menu.md", `would open spring-lunch/sheet.txt at ${host}`]]);
  assert.equal(existsSync(join(cwd, "spring-lunch")), false);
  assert.equal(opened, before);
});

test("a dry run after a real run says that all is unchanged", async () => {
  const cwd = newDirectory();
  assert.equal((await potluck(cwd, "event.json")).status, 0);
  const before = opened;

  assert.match(readFileSync(join(cwd, "spring-lunch/sheet.txt"), "utf8"), /^sheet-\d+\n$/);
  assert.match(readFileSync(join(cwd, "spring-lunch/menu.md"), "utf8"), /- \[ \] pie\n- \[ \] salad/);
  assert.deepEqual((await potluck(cwd, "--dry-run", "event.json")).lines, ["unchanged spring-lunch", "unchanged spring-lunch/menu.md", "unchanged spring-lunch/sheet.txt"]);
  assert.equal((await potluck(cwd, "event.json")).status, 0);
  assert.equal(opened, before);
});

test("a real run does the rest of a setup that was started by hand", async () => {
  const cwd = newDirectory();
  mkdirSync(join(cwd, "spring-lunch"));

  assert.equal((await potluck(cwd, "event.json")).status, 0);

  assert.equal(existsSync(join(cwd, "spring-lunch/menu.md")), true);
  assert.equal(existsSync(join(cwd, "spring-lunch/sheet.txt")), true);
});
