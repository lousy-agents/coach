/**
 * A relative import in an analysed first-party TypeScript file that resolves on disk to a JavaScript file under the
 * roots names that file as imported, whatever the tsconfig says (#1180(b)). Standard relative resolution only: the
 * extension and index probing a bundler or Node does for a relative path, never baseUrl, paths, package exports or
 * node_modules. The request names the JavaScript files on disk under the roots as listing_paths.
 *
 * Rows labelled "red" fail before the change; rows labelled "guard" pass before and after it and pin what must not move.
 */
import assert from "node:assert/strict";
import { describe, test } from "node:test";

import { file, runSidecar, type WireResponse } from "./__tests__/project-sidecar-harness.js";

interface WireRootScope {
  root: string;
  listed_javascript_paths?: string[];
  imported_javascript_paths?: string[];
  javascript_importers?: Record<string, string[]>;
}

function rootScopes(response: WireResponse): WireRootScope[] {
  return (response as unknown as { root_scopes?: WireRootScope[] }).root_scopes ?? [];
}

const allowJsOff = { module: "commonjs", moduleResolution: "node10" };
const allowJsOn = { ...allowJsOff, allowJs: true };

async function importedWith(
  compilerOptions: Record<string, unknown>,
  indexSource: string,
  listing: string[],
  extra: ReturnType<typeof file>[] = [],
  include: string[] = ["src"],
): Promise<WireRootScope | undefined> {
  const { response, exitCode } = await runSidecar({
    roots: ["."],
    listing_paths: listing,
    files: [
      file("tsconfig.json", JSON.stringify({ compilerOptions, include })),
      file("src/index.ts", indexSource),
      ...extra,
    ],
  });
  assert.equal(exitCode, 0, JSON.stringify(response));
  return rootScopes(response)[0];
}

describe("an imported JavaScript file is named whatever the tsconfig says (#1180(b))", () => {
  test("red: an extensionless relative import of a JavaScript file is imported with allowJs off", async () => {
    const scope = await importedWith(allowJsOff, `import { h } from "./helper";\nexport const I = h;\n`, ["src/helper.js"]);

    assert.deepEqual(scope?.imported_javascript_paths, ["src/helper.js"], JSON.stringify(scope));
  });

  test("red: a relative import that names the .js extension is imported with allowJs off", async () => {
    const scope = await importedWith(allowJsOff, `import { h } from "./helper.js";\nexport const I = h;\n`, ["src/helper.js"]);

    assert.deepEqual(scope?.imported_javascript_paths, ["src/helper.js"], JSON.stringify(scope));
  });

  test("red: a relative import that is a directory resolves to its index.js", async () => {
    const scope = await importedWith(allowJsOff, `import { h } from "./lib";\nexport const I = h;\n`, ["src/lib/index.js"]);

    assert.deepEqual(scope?.imported_javascript_paths, ["src/lib/index.js"], JSON.stringify(scope));
  });

  test("red: .jsx, .mjs and .cjs files are named by their own extension", async () => {
    const scope = await importedWith(
      allowJsOff,
      `import "./a.jsx";\nimport "./b.mjs";\nimport "./c.cjs";\nexport const I = 1;\n`,
      ["src/a.jsx", "src/b.mjs", "src/c.cjs"],
    );

    assert.deepEqual(scope?.imported_javascript_paths, ["src/a.jsx", "src/b.mjs", "src/c.cjs"], JSON.stringify(scope));
  });

  test("red: a require call and a dynamic import of a relative JavaScript file are imports too", async () => {
    const scope = await importedWith(
      allowJsOff,
      `const a = require("./a");\nexport const load = () => import("./b");\nexport const I = a;\n`,
      ["src/a.js", "src/b.js"],
    );

    assert.deepEqual(scope?.imported_javascript_paths, ["src/a.js", "src/b.js"], JSON.stringify(scope));
  });

  test("red: an import-equals require of a relative JavaScript file is an import", async () => {
    const scope = await importedWith(allowJsOff, `import h = require("./helper");\nexport const I = h;\n`, ["src/helper.js"]);

    assert.deepEqual(scope?.imported_javascript_paths, ["src/helper.js"], JSON.stringify(scope));
  });

  test("red: a re-export of a relative JavaScript file is an import", async () => {
    const scope = await importedWith(allowJsOff, `export { h } from "./helper";\n`, ["src/helper.js"]);

    assert.deepEqual(scope?.imported_javascript_paths, ["src/helper.js"], JSON.stringify(scope));
  });

  test("red: a JavaScript file with a declaration file beside it still counts, because the .d.ts stands in for it", async () => {
    const scope = await importedWith(
      allowJsOff,
      `import { h } from "./legacy.js";\nexport const I = h;\n`,
      ["src/legacy.js"],
      [file("src/legacy.d.ts", `export declare const h: number;\n`)],
    );

    assert.deepEqual(scope?.imported_javascript_paths, ["src/legacy.js"], JSON.stringify(scope));
  });

  test("red: the file is named once however many files import it", async () => {
    const scope = await importedWith(
      allowJsOff,
      `import { h } from "./helper";\nexport const I = h;\n`,
      ["src/helper.js"],
      [file("src/other.ts", `import { h } from "./helper.js";\nexport const J = h;\n`)],
    );

    assert.deepEqual(scope?.imported_javascript_paths, ["src/helper.js"], JSON.stringify(scope));
  });
});

describe("what the relative-import rule leaves as it was (#1180(b))", () => {
  test("guard: a JavaScript file nothing imports is not named, though it is on disk under the roots", async () => {
    const scope = await importedWith(allowJsOff, `export const I = 1;\n`, ["src/unused.js"]);

    assert.equal(scope?.imported_javascript_paths, undefined, JSON.stringify(scope));
    assert.equal(scope?.listed_javascript_paths, undefined, JSON.stringify(scope));
  });

  test("guard: an import in a file the project reaches but does not list is not read, because that file is not analysed", async () => {
    const scope = await importedWith(
      allowJsOff,
      `import { r } from "./reached";\nexport const I = r;\n`,
      ["src/helper.js"],
      [file("src/reached.ts", `import { h } from "./helper";\nexport const r = h;\n`)],
      ["src/index.ts"],
    );

    assert.equal(scope?.imported_javascript_paths, undefined, JSON.stringify(scope));
  });

  test("guard: a type-only import of a JavaScript file does not count", async () => {
    const scope = await importedWith(allowJsOff, `import type { H } from "./helper";\nexport type I = H;\n`, ["src/helper.js"]);

    assert.equal(scope?.imported_javascript_paths, undefined, JSON.stringify(scope));
  });

  test("guard: ./foo.js that resolves to foo.ts is TypeScript, not JavaScript, even when a foo.js is on disk too", async () => {
    const scope = await importedWith(
      allowJsOff,
      `import { f } from "./foo.js";\nexport const I = f;\n`,
      ["src/foo.js"],
      [file("src/foo.ts", `export const f = 1;\n`)],
    );

    assert.equal(scope?.imported_javascript_paths, undefined, JSON.stringify(scope));
  });

  test("guard: an extensionless import prefers foo.ts to a foo.js beside it", async () => {
    const scope = await importedWith(
      allowJsOff,
      `import { f } from "./foo";\nexport const I = f;\n`,
      ["src/foo.js"],
      [file("src/foo.ts", `export const f = 1;\n`)],
    );

    assert.equal(scope?.imported_javascript_paths, undefined, JSON.stringify(scope));
  });

  test("guard: a bare specifier is never resolved to JavaScript on disk, even when the name matches a file", async () => {
    const scope = await importedWith(allowJsOff, `import { h } from "helper";\nexport const I = h;\n`, ["src/helper.js"]);

    assert.equal(scope?.imported_javascript_paths, undefined, JSON.stringify(scope));
  });

  test("guard: a tsconfig paths alias is not followed to JavaScript on disk", async () => {
    const scope = await importedWith(
      { ...allowJsOff, baseUrl: ".", paths: { "@app/*": ["src/*"] } },
      `import { h } from "@app/helper";\nexport const I = h;\n`,
      ["src/helper.js"],
    );

    assert.equal(scope?.imported_javascript_paths, undefined, JSON.stringify(scope));
  });

  test("guard: JavaScript outside the roots is not named, because the request carries none of it", async () => {
    const { response } = await runSidecar({
      roots: ["app"],
      files: [
        file("app/tsconfig.json", JSON.stringify({ compilerOptions: allowJsOff })),
        file("app/index.ts", `import { o } from "../shared/outside";\nexport const I = o;\n`),
      ],
    });

    assert.equal(rootScopes(response)[0]?.imported_javascript_paths, undefined, JSON.stringify(rootScopes(response)));
  });

  test("guard: a file the project lists is listed, not also imported", async () => {
    const scope = await importedWith(
      allowJsOn,
      `import { a } from "./a";\nexport const I = a;\n`,
      ["src/a.js"],
    );

    assert.deepEqual(scope?.listed_javascript_paths, ["src/a.js"], JSON.stringify(scope));
    assert.equal(scope?.imported_javascript_paths, undefined, JSON.stringify(scope));
  });

  test("guard: with allowJs on, a file the program holds is named once, not once as held and once as imported", async () => {
    const scope = await importedWith(allowJsOn, `import { h } from "./helper";\nexport const I = h;\n`, ["src/helper.js"], [], ["src/index.ts"]);

    assert.deepEqual(scope?.imported_javascript_paths, ["src/helper.js"], JSON.stringify(scope));
  });

  test("guard: JavaScript under node_modules is not named, though a relative path reaches it", async () => {
    const scope = await importedWith(allowJsOff, `import { d } from "../node_modules/dep/index";\nexport const I = d;\n`, ["node_modules/dep/index.js"]);

    assert.equal(scope?.imported_javascript_paths, undefined, JSON.stringify(scope));
  });

  test("guard: naming the file changes no import edge and no coverage count", async () => {
    const files = [
      file("tsconfig.json", JSON.stringify({ compilerOptions: allowJsOff, include: ["src"] })),
      file("src/index.ts", `import { h } from "./helper";\nexport const I = h;\n`),
    ];

    const without = await runSidecar({ roots: ["."], files });
    const named = await runSidecar({ roots: ["."], listing_paths: ["src/helper.js"], files });

    assert.deepEqual(named.response.import_edges, without.response.import_edges, JSON.stringify(named.response.import_edges));
    assert.deepEqual(named.response.coverage.counts, without.response.coverage.counts);
    assert.deepEqual(named.response.coverage.diagnostics, without.response.coverage.diagnostics);
  });
});

describe("the analysed files that import JavaScript are named beside it (#1180(b) follow-up)", () => {
  test("red: each JavaScript file is named with the file that imports it", async () => {
    const scope = await importedWith(
      allowJsOff,
      `import { a } from "./a";\nimport { b } from "./b.js";\nexport const I = a + b;\n`,
      ["src/a.js", "src/b.js"],
    );

    assert.deepEqual(scope?.javascript_importers, { "src/a.js": ["src/index.ts"], "src/b.js": ["src/index.ts"] }, JSON.stringify(scope));
  });

  test("red: every analysed file that imports a JavaScript file is named, in path order", async () => {
    const scope = await importedWith(
      allowJsOff,
      `import { h } from "./helper";\nexport const I = h;\n`,
      ["src/helper.js"],
      [file("src/another.ts", `import { h } from "./helper.js";\nexport const J = h;\n`)],
    );

    assert.deepEqual(scope?.javascript_importers, { "src/helper.js": ["src/another.ts", "src/index.ts"] }, JSON.stringify(scope));
  });

  test("guard: a file whose import reaches TypeScript, not JavaScript, names no importer", async () => {
    const scope = await importedWith(
      allowJsOff,
      `import { f } from "./foo.js";\nexport const I = f;\n`,
      ["src/foo.js"],
      [file("src/foo.ts", `export const f = 1;\n`)],
    );

    assert.equal(scope?.javascript_importers, undefined, JSON.stringify(scope));
  });

  test("guard: no importer is named when no JavaScript is imported", async () => {
    const scope = await importedWith(allowJsOff, `export const I = 1;\n`, ["src/unused.js"]);

    assert.equal(scope?.javascript_importers, undefined, JSON.stringify(scope));
  });
});

describe("a re-export that carries types only is not an import of the file (G9)", () => {
  test("guard: export type { H } from a JavaScript file does not count", async () => {
    const scope = await importedWith(allowJsOff, `export type { H } from "./helper";\n`, ["src/helper.js"]);

    assert.equal(scope?.imported_javascript_paths, undefined, JSON.stringify(scope));
  });

  test("guard: export type * from a JavaScript file does not count", async () => {
    const scope = await importedWith(allowJsOff, `export type * from "./helper";\n`, ["src/helper.js"]);

    assert.equal(scope?.imported_javascript_paths, undefined, JSON.stringify(scope));
  });
});
