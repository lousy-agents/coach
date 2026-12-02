/**
 * The JavaScript files a project lists (#1065): the request names them as paths with no bytes, the sidecar makes them
 * exist so a tsconfig's include can list them, and each root says which it lists. They are not candidates, they are
 * not read, and naming them changes nothing else the sidecar reports.
 */
import assert from "node:assert/strict";
import { describe, test } from "node:test";

import { file, runSidecar, type WireResponse } from "./__tests__/project-sidecar-harness.js";

interface WireRootScope {
  root: string;
  candidate_files: number;
  analyzed_files: number;
  unanalyzed_paths?: string[];
  listed_files?: number;
  listed_javascript_paths?: string[];
  imported_javascript_paths?: string[];
}

function rootScopes(response: WireResponse): WireRootScope[] {
  return (response as unknown as { root_scopes?: WireRootScope[] }).root_scopes ?? [];
}

const compilerOptions = { module: "commonjs", moduleResolution: "node10", allowJs: true };

describe("root_scopes listed_javascript_paths (#1065)", () => {
  test("a project that includes a directory lists the JavaScript files under it, and they are not candidates", async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["."],
      listing_paths: ["src/a.js", "src/b.jsx", "src/c.mjs", "src/d.cjs"],
      files: [
        file("tsconfig.json", JSON.stringify({ compilerOptions: { ...compilerOptions, jsx: "preserve" }, include: ["src"] })),
        file("src/x.ts", `export const X = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    const [scope] = rootScopes(response);
    assert.deepEqual(scope?.listed_javascript_paths, ["src/a.js", "src/b.jsx", "src/c.mjs", "src/d.cjs"], JSON.stringify(scope));
    assert.equal(scope?.candidate_files, 1, `only src/x.ts is a candidate: ${JSON.stringify(scope)}`);
    assert.equal(scope?.unanalyzed_paths, undefined, JSON.stringify(scope));
    assert.equal(response.coverage.complete, true, "the sidecar's own coverage is unchanged; the Go side names the cause");
  });

  test("an include that matches only TypeScript lists no JavaScript file, though one is named", async () => {
    const { response } = await runSidecar({
      roots: ["."],
      listing_paths: ["legacy/old.js"],
      files: [
        file("tsconfig.json", JSON.stringify({ compilerOptions, include: ["**/*.ts"] })),
        file("src/x.ts", `export const X = 1;\n`),
      ],
    });

    assert.equal(rootScopes(response)[0]?.listed_javascript_paths, undefined, JSON.stringify(rootScopes(response)));
  });

  test("a JavaScript file only an import reaches is not listed", async () => {
    const { response } = await runSidecar({
      roots: ["."],
      listing_paths: ["src/helper.js"],
      files: [
        file("tsconfig.json", JSON.stringify({ compilerOptions, include: ["src/index.ts"] })),
        file("src/index.ts", `import { h } from "./helper";\nexport const I = h;\n`),
      ],
    });

    assert.equal(rootScopes(response)[0]?.listed_javascript_paths, undefined, JSON.stringify(rootScopes(response)));
  });

  test("a JavaScript file only an import reaches is named as imported, by path alone", async () => {
    const { response } = await runSidecar({
      roots: ["."],
      listing_paths: ["src/helper.js"],
      files: [
        file("tsconfig.json", JSON.stringify({ compilerOptions, include: ["src/index.ts"] })),
        file("src/index.ts", `import { h } from "./helper";\nexport const I = h;\n`),
      ],
    });

    assert.deepEqual(rootScopes(response)[0]?.imported_javascript_paths, ["src/helper.js"], JSON.stringify(rootScopes(response)));
  });

  test("a specifier ./foo.js that resolves to foo.ts is not a JavaScript file in the program", async () => {
    const { response } = await runSidecar({
      roots: ["."],
      files: [
        file("tsconfig.json", JSON.stringify({ compilerOptions, include: ["src"] })),
        file("src/index.ts", `import { f } from "./foo.js";\nexport const I = f;\n`),
        file("src/foo.ts", `export const f = 1;\n`),
      ],
    });

    assert.equal(rootScopes(response)[0]?.imported_javascript_paths, undefined, JSON.stringify(rootScopes(response)));
  });

  test("JavaScript the program holds from node_modules is not named, however deep the compiler reads it", async () => {
    const { response } = await runSidecar({
      roots: ["."],
      files: [
        file("tsconfig.json", JSON.stringify({ compilerOptions: { ...compilerOptions, maxNodeModuleJsDepth: 2 }, include: ["src"] })),
        file("src/index.ts", `import { d } from "dep";\nexport const I = d;\n`),
        file("node_modules/dep/package.json", JSON.stringify({ name: "dep", version: "1.0.0", main: "index.js" })),
        file("node_modules/dep/index.js", `exports.d = 1;\n`),
      ],
    });

    assert.equal(rootScopes(response)[0]?.imported_javascript_paths, undefined, JSON.stringify(rootScopes(response)));
  });

  test("JavaScript under a nested node_modules is not named either", async () => {
    const { response } = await runSidecar({
      roots: ["."],
      files: [
        file("tsconfig.json", JSON.stringify({ compilerOptions: { ...compilerOptions, maxNodeModuleJsDepth: 2 }, include: ["packages"] })),
        file("packages/x/src/index.ts", `import { d } from "dep";\nexport const I = d;\n`),
        file("packages/x/node_modules/dep/package.json", JSON.stringify({ name: "dep", version: "1.0.0", main: "index.js" })),
        file("packages/x/node_modules/dep/index.js", `exports.d = 1;\n`),
      ],
    });

    assert.equal(rootScopes(response)[0]?.imported_javascript_paths, undefined, JSON.stringify(rootScopes(response)));
  });

  test("a file the project lists is listed, not also imported", async () => {
    const { response } = await runSidecar({
      roots: ["."],
      listing_paths: ["src/a.js"],
      files: [
        file("tsconfig.json", JSON.stringify({ compilerOptions, include: ["src"] })),
        file("src/index.ts", `import { a } from "./a";\nexport const I = a;\n`),
      ],
    });

    const [scope] = rootScopes(response);
    assert.deepEqual(scope?.listed_javascript_paths, ["src/a.js"], JSON.stringify(scope));
    assert.equal(scope?.imported_javascript_paths, undefined, JSON.stringify(scope));
  });

  test("only the roots that hold a listed file name it", async () => {
    const { response } = await runSidecar({
      roots: ["a", "b"],
      listing_paths: ["a/x.js", "b/y.js"],
      files: [
        file("a/tsconfig.json", JSON.stringify({ compilerOptions })),
        file("b/tsconfig.json", JSON.stringify({ compilerOptions, include: ["*.ts"] })),
        file("a/p.ts", `export const P = 1;\n`),
        file("b/q.ts", `export const Q = 1;\n`),
      ],
    });

    const scopes = rootScopes(response);
    assert.deepEqual(scopes.find((s) => s.root === "a")?.listed_javascript_paths, ["a/x.js"], JSON.stringify(scopes));
    assert.equal(scopes.find((s) => s.root === "b")?.listed_javascript_paths, undefined, JSON.stringify(scopes));
  });
});

describe("naming a JavaScript file changes nothing else the sidecar reports (#1065)", () => {
  const files = [
    file("tsconfig.json", JSON.stringify({ compilerOptions, include: ["src"] })),
    file("src/index.ts", `import { h } from "./helper";\nimport { k } from "./kept.js";\nexport const I = [h, k];\n`),
    file("src/kept.ts", `export const k = 1;\n`),
  ];

  test("an import of a named JavaScript file resolves as it does when the file is not named, and the counts are unchanged", async () => {
    const without = await runSidecar({ roots: ["."], files });
    const named = await runSidecar({ roots: ["."], listing_paths: ["src/helper.js", "src/kept.js"], files });

    assert.deepEqual(named.response.import_edges, without.response.import_edges, JSON.stringify(named.response.import_edges));
    assert.deepEqual(named.response.coverage.counts, without.response.coverage.counts);
    assert.equal(named.response.coverage.complete, without.response.coverage.complete);
    assert.deepEqual(named.response.coverage.diagnostics, without.response.coverage.diagnostics);
  });
});
