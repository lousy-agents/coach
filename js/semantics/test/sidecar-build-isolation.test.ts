/**
 * No test file rebuilds the vendored sidecar (#1117). `node --test` runs test files at the same time, and a file that ran
 * `npm run build:project-sidecar` in a hook deleted and re-copied bin/project-sidecar while another file's tests were
 * spawning the sidecar from it, so a test failed now and then with ERR_MODULE_NOT_FOUND for a file the copy had not yet
 * written back. The build belongs before the run: `npm test` and mise's js-test do it first.
 */
import assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, test } from "node:test";

const TEST_SOURCE_DIR = fileURLToPath(new URL("../test", import.meta.url));
const AGENTS_FILE = fileURLToPath(new URL("../../../AGENTS.md", import.meta.url));

// How a test file shells out to a build tool: a child_process call whose command is npm or mise.
const SHELLS_OUT_TO_A_BUILD_TOOL = /\b(exec|execSync|execFile|execFileSync|spawn|spawnSync)\(\s*["'`](npm|mise)\b/;

function testSources(directory: string): string[] {
  return readdirSync(directory, { withFileTypes: true }).flatMap((entry) => {
    const path = join(directory, entry.name);
    if (entry.isDirectory()) return testSources(path);
    return entry.name.endsWith(".ts") ? [path] : [];
  });
}

describe("the vendored sidecar is built before the tests run, never by one of them (#1117)", () => {
  const rebuilders = (pattern: RegExp): string[] =>
    testSources(TEST_SOURCE_DIR)
      .filter((path) => !path.endsWith("sidecar-build-isolation.test.ts"))
      .filter((path) => pattern.test(readFileSync(path, "utf8")));

  test("no test file runs the sidecar build script or its npm script", () => {
    assert.deepEqual(rebuilders(/build:project-sidecar|build-project-sidecar/), []);
  });

  test("no test file shells out to npm or mise, which a build would need", () => {
    assert.deepEqual(rebuilders(SHELLS_OUT_TO_A_BUILD_TOOL), []);
  });

  test("the pattern for shelling out recognises every way of calling npm or mise from a test", () => {
    const calls = [
      'execFileSync("npm", ["run", "x"])',
      'execSync("npm run x")',
      "spawnSync('mise', ['run', 'x'])",
      'spawn("npm", ["run", "x"])',
      'execFile("mise", ["run", "x"], cb)',
      "exec(`npm run x`)",
      'spawnSync("mise", ["run", "project-sidecar-build"])',
    ];
    assert.deepEqual(
      calls.filter((call) => !SHELLS_OUT_TO_A_BUILD_TOOL.test(call)),
      [],
    );
    assert.equal(SHELLS_OUT_TO_A_BUILD_TOOL.test('spawnSync("node", ["script.js"])'), false, "node itself is how a test runs a script");
  });

  test("the single-test command AGENTS.md documents builds the sidecar before the tests, as npm test does", () => {
    const documented = readFileSync(AGENTS_FILE, "utf8");
    const sequence = documented.match(/npm run build:backend[^\n]*build:test/);
    assert.ok(sequence, "AGENTS.md documents the JS single-test sequence");
    assert.ok(sequence[0].includes("npm run build:project-sidecar"), `the documented sequence is: ${sequence[0]}`);
  });
});
