import assert from "node:assert/strict";
import { describe, test } from "node:test";

import { file, runSidecarWithin, type WireResponse } from "./__tests__/project-sidecar-harness.js";

describe("tsconfig extends of \".\" and \"..\" through the package.json tsconfig field (#1154)", { concurrency: false }, () => {
  const withinTenSeconds = { timeout: 10_000 };
  const bundler = { moduleResolution: "bundler", module: "esnext", target: "es2022" };
  const hangBudgetMs = 8_000;

  function cycleDiagnostics(response: WireResponse) {
    return (response.coverage.diagnostics ?? []).filter((d) => d.code === "ts_extends_cycle");
  }

  const cycleMessages = (response: WireResponse) => cycleDiagnostics(response).map((d) => d.message);

  function scan(files: ReturnType<typeof file>[]) {
    return runSidecarWithin(hangBudgetMs, { roots: ["."], files });
  }

  test("an extends of \".\" reads the tsconfig field of the directory's package.json before its tsconfig.json, so it is not a cycle when the field names another config (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("package.json", JSON.stringify({ tsconfig: "./custom.json" })),
      file("tsconfig.json", JSON.stringify({ extends: ".", compilerOptions: bundler, include: ["src"] })),
      file("custom.json", JSON.stringify({})),
      file("src/a.ts", `export const a = 1;\n`),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 0, JSON.stringify(response.coverage.diagnostics));
    assert.equal(response.coverage.complete, true, JSON.stringify(response.coverage));
  });

  test("a loop through the config that the package.json tsconfig field names, reached by \".\", is found (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("tsconfig.json", JSON.stringify({ files: [], references: [{ path: "./b/x.json" }] })),
      file("b/package.json", JSON.stringify({ tsconfig: "./custom.json" })),
      file("b/x.json", JSON.stringify({ extends: ".", compilerOptions: bundler })),
      file("b/custom.json", JSON.stringify({ extends: "./x.json" })),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 1, JSON.stringify(response.coverage.diagnostics));
  });

  test("a loop through the config that the parent's package.json tsconfig field names, reached by \"..\", is found (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("package.json", JSON.stringify({ tsconfig: "./custom.json" })),
      file("custom.json", JSON.stringify({ extends: "./pkg/tsconfig.json", compilerOptions: bundler, include: ["src"] })),
      file("pkg/tsconfig.json", JSON.stringify({ extends: ".." })),
      file("src/a.ts", `export const a = 1;\n`),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 1, JSON.stringify(response.coverage.diagnostics));
  });

  test("a tsconfig field that names a file the request does not hold, or names none, leaves \".\" at the directory's tsconfig.json (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("a/package.json", JSON.stringify({ tsconfig: "./not-there.json" })),
      file("a/tsconfig.json", JSON.stringify({ extends: ".", compilerOptions: bundler })),
      file("b/package.json", JSON.stringify({ tsconfig: 5 })),
      file("b/tsconfig.json", JSON.stringify({ extends: ".", compilerOptions: bundler })),
      file("c/package.json", JSON.stringify({ tsconfig: "/custom.json" })),
      file("c/tsconfig.json", JSON.stringify({ extends: ".", compilerOptions: bundler })),
      file("c/custom.json", JSON.stringify({})),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.deepEqual(
      cycleDiagnostics(response).map((d) => d.path),
      ["a/tsconfig.json", "b/tsconfig.json", "c/tsconfig.json"],
      JSON.stringify(response.coverage.diagnostics),
    );
  });

  test("a tsconfig field is read as an extends path: .json is added when left off, and a parent directory is allowed (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("a/package.json", JSON.stringify({ tsconfig: "./custom" })),
      file("a/tsconfig.json", JSON.stringify({ extends: ".", compilerOptions: bundler })),
      file("a/custom.json", JSON.stringify({ extends: "./tsconfig.json" })),
      file("b/inner/package.json", JSON.stringify({ tsconfig: "../outer.json" })),
      file("b/inner/tsconfig.json", JSON.stringify({ extends: ".", compilerOptions: bundler })),
      file("b/outer.json", JSON.stringify({ extends: "./inner/tsconfig.json" })),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    const messages = cycleDiagnostics(response).map((d) => d.message);
    assert.equal(messages.length, 2, JSON.stringify(response.coverage.diagnostics));
    assert.ok(messages.some((m) => /a\/tsconfig\.json -> a\/custom\.json -> a\/tsconfig\.json/.test(m)), messages.join("\n"));
    assert.ok(messages.some((m) => /b\/inner\/tsconfig\.json -> b\/outer\.json -> b\/inner\/tsconfig\.json/.test(m)), messages.join("\n"));
  });

  test("a tsconfig field that names a directory reads that directory's tsconfig.json, so \".\" is not a cycle (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("package.json", JSON.stringify({ tsconfig: "./sub" })),
      file("tsconfig.json", JSON.stringify({ extends: ".", compilerOptions: bundler, include: ["src"] })),
      file("sub/tsconfig.json", JSON.stringify({ compilerOptions: { strict: true } })),
      file("sub/s.ts", `export const s = 1;\n`),
      file("src/a.ts", `export const a = 1;\n`),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 0, JSON.stringify(response.coverage.diagnostics));
    assert.equal(response.coverage.complete, true, JSON.stringify(response.coverage));
  });

  test("a loop through the tsconfig.json of a directory that the package.json field names is found, from a base that is not named tsconfig (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("tsconfig.json", JSON.stringify({ extends: "./d/x.json", compilerOptions: bundler, include: ["src"] })),
      file("d/package.json", JSON.stringify({ tsconfig: "./sub" })),
      file("d/x.json", JSON.stringify({ extends: "." })),
      file("d/sub/tsconfig.json", JSON.stringify({ extends: "../x.json" })),
      file("src/a.ts", `export const a = 1;\n`),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 1, JSON.stringify(response.coverage.diagnostics));
  });

  test("a field that names a directory, with the directory's own tsconfig.json, is not a cycle when the config is beside the package.json (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("pkg/package.json", JSON.stringify({ tsconfig: "./cfg" })),
      file("pkg/tsconfig.json", JSON.stringify({ extends: ".", compilerOptions: bundler, include: ["src"] })),
      file("pkg/cfg/tsconfig.json", JSON.stringify({ compilerOptions: { strict: true } })),
      file("pkg/src/a.ts", `export const a = 1;\n`),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 0, JSON.stringify(response.coverage.diagnostics));
  });

  test("a directory named like a .json file reads its tsconfig.json (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("a/package.json", JSON.stringify({ tsconfig: "./x.json" })),
      file("a/tsconfig.json", JSON.stringify({ extends: ".", compilerOptions: bundler })),
      file("a/x.json/tsconfig.json", JSON.stringify({ compilerOptions: { strict: true } })),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 0, JSON.stringify(response.coverage.diagnostics));
  });

  test("a field is read as tsc reads it: an extensionless file, an upper-case .JSON file and comments in package.json are not followed, a backslash is a separator (#1154)", withinTenSeconds, async () => {
    const selfCycle = /a\/tsconfig\.json -> a\/tsconfig\.json/;
    const own = (directory: string, manifest: string, extra: ReturnType<typeof file>[]) => [
      file(`${directory}/package.json`, manifest),
      file(`${directory}/tsconfig.json`, JSON.stringify({ extends: ".", compilerOptions: bundler })),
      ...extra,
    ];
    const cases: [string, string, ReturnType<typeof file>[], boolean][] = [
      ["extensionless", JSON.stringify({ tsconfig: "./custom" }), [file("a/custom", JSON.stringify({ extends: "./tsconfig.json" }))], true],
      ["upper-case", JSON.stringify({ tsconfig: "./Custom.JSON" }), [file("a/Custom.JSON", JSON.stringify({}))], true],
      ["comment", `{"tsconfig":"./custom.json"} // note`, [file("a/custom.json", JSON.stringify({}))], true],
      ["backslash", JSON.stringify({ tsconfig: ".\\custom.json" }), [file("a/custom.json", JSON.stringify({}))], false],
      ["empty", JSON.stringify({ tsconfig: "" }), [file("a.json", JSON.stringify({}))], true],
    ];
    for (const [name, manifest, extra, expectCycle] of cases) {
      const { response, exitCode } = await scan(own("a", manifest, extra));
      assert.equal(exitCode, 0, `${name}: ${JSON.stringify(response)}`);
      const messages = cycleMessages(response);
      assert.equal(messages.length, expectCycle ? 1 : 0, `${name}: ${JSON.stringify(response.coverage.diagnostics)}`);
      if (expectCycle) assert.match(messages[0], selfCycle, name);
    }
  });
  test("a field that resolves to the repository root reads the root's tsconfig.json, however it is written (#1154)", withinTenSeconds, async () => {
    for (const field of ["..", "../", "./.."]) {
      const { response, exitCode } = await scan([
        file("tsconfig.json", JSON.stringify({ compilerOptions: bundler })),
        file("d/package.json", JSON.stringify({ tsconfig: field })),
        file("d/tsconfig.json", JSON.stringify({ extends: ".", include: ["src"] })),
        file("d/src/a.ts", `export const a = 1;\n`),
      ]);
      assert.equal(exitCode, 0, `${field}: ${JSON.stringify(response)}`);

      assert.equal(cycleDiagnostics(response).length, 0, `${field}: ${JSON.stringify(response.coverage.diagnostics)}`);
    }
  });

  test("a loop through the root's tsconfig.json, reached by a field that resolves to the repository root, is found (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("tsconfig.json", JSON.stringify({ extends: "./d/x.json", compilerOptions: bundler, include: ["src"] })),
      file("d/package.json", JSON.stringify({ tsconfig: ".." })),
      file("d/x.json", JSON.stringify({ extends: "." })),
      file("src/a.ts", `export const a = 1;\n`),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 1, JSON.stringify(response.coverage.diagnostics));
  });

  test("a name ending in .json is that file, then that name with .json added, then the directory (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("a/package.json", JSON.stringify({ tsconfig: "./foo.json" })),
      file("a/tsconfig.json", JSON.stringify({ extends: ".", compilerOptions: bundler })),
      file("a/foo.json.json", JSON.stringify({})),
      file("a/foo.json/tsconfig.json", JSON.stringify({ extends: "../tsconfig.json" })),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 0, JSON.stringify(response.coverage.diagnostics));
  });

  test("a field that resolves to the repository root is not a file named .json at the root (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("tsconfig.json", JSON.stringify({ compilerOptions: bundler })),
      file(".json", JSON.stringify({ extends: "./d/tsconfig.json" })),
      file("d/package.json", JSON.stringify({ tsconfig: ".." })),
      file("d/tsconfig.json", JSON.stringify({ extends: ".", include: ["src"] })),
      file("d/src/a.ts", `export const a = 1;\n`),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 0, JSON.stringify(response.coverage.diagnostics));
  });

  // Known difference (#1154): tsc follows the tsconfig field of a package.json that starts with a UTF-8 byte order mark, but
  // the compiler inside the sidecar does not, so the sidecar must not follow it either: following it here would send a
  // config that the compiler then extends onto itself, which hangs. The false cycle this reports is the safe side of it.
  test("a package.json that starts with a byte order mark has its tsconfig field left unread, as the compiler in the sidecar leaves it (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("a/package.json", `\uFEFF${JSON.stringify({ tsconfig: "./custom.json" })}`),
      file("a/tsconfig.json", JSON.stringify({ extends: ".", compilerOptions: bundler })),
      file("a/custom.json", JSON.stringify({})),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.match(cycleDiagnostics(response)[0]?.message ?? "", /a\/tsconfig\.json -> a\/tsconfig\.json/, JSON.stringify(response.coverage.diagnostics));
  });

  test("a loop through the root's tsconfig.json, closed by a field of \"..\" in a top-level directory, is found from a config that extends \".\" (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("tsconfig.json", JSON.stringify({ extends: "./pkg/tsconfig.app.json", compilerOptions: bundler })),
      file("pkg/package.json", JSON.stringify({ tsconfig: ".." })),
      file("pkg/tsconfig.app.json", JSON.stringify({ extends: "." })),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 1, JSON.stringify(response.coverage.diagnostics));
  });

  test("a name ending in .json is that file before that name with .json added, when both are there (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("a/package.json", JSON.stringify({ tsconfig: "./both.json" })),
      file("a/tsconfig.json", JSON.stringify({ extends: ".", compilerOptions: bundler })),
      file("a/both.json", JSON.stringify({})),
      file("a/both.json.json", JSON.stringify({ extends: "./tsconfig.json" })),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 0, JSON.stringify(response.coverage.diagnostics));
  });

});
