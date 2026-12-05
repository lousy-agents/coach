/**
 * A static import in the code searched for a route handler that resolves to no file in the snapshot, and is neither a built-in
 * module nor a package a package.json on the importing file's chain declares, is a module the search never reads. It records
 * the unresolved-import gap, naming the file and the specifier (#1260). The covered code is the one #1255 uses: the file that
 * registers a handler, the file that declares it, and the first-party modules those import statically, transitively.
 *
 * Rows labelled "red" fail before the change; rows labelled "guard" pass before and after it.
 */
import assert from "node:assert/strict";
import { describe, test } from "node:test";

import { file, runSidecar, type WireDiagnostic } from "./__tests__/project-sidecar-harness.js";

const GAP = "ts_reachability_unestablished_import_gap";
const APP = [
  "interface App {",
  "  get(path: string, ...handlers: Array<(req: unknown, res: unknown) => void>): void;",
  "}",
  "declare const app: App;",
  "",
].join("\n");
const TSCONFIG = file("tsconfig.json", JSON.stringify({ compilerOptions: { module: "esnext", moduleResolution: "bundler", target: "es2022" } }));

function handlerFile(imports: string): string {
  return `${imports}${APP}export function h(req: unknown, res: unknown): void {\n  console.log(req, res);\n}\napp.get("/x", h);\n`;
}

async function gaps(files: Array<ReturnType<typeof file>>): Promise<WireDiagnostic[]> {
  const { response, exitCode } = await runSidecar({ files: [TSCONFIG, ...files] });
  assert.equal(exitCode, 0, JSON.stringify(response));
  assert.equal(response.error, undefined, JSON.stringify(response));
  return (response.coverage.diagnostics ?? []).filter((d) => d.code === GAP);
}

function assertNames(found: WireDiagnostic[], path: string, specifier: string): void {
  assert.equal(found.length, 1, JSON.stringify(found));
  assert.equal(found[0]?.path, path);
  assert.ok(found[0]?.message.includes(specifier), `the cause names ${specifier}: ${JSON.stringify(found)}`);
}

describe("an unresolved import that is no established package, in the code searched for a handler (#1260)", () => {
  for (const [form, imports, specifier] of [
    ["a bare specifier only baseUrl would resolve", 'import { g } from "pkg/util/g";\nconsole.log(g);\n', "pkg/util/g"],
    ["a relative specifier that names no file", 'import { g } from "./missing";\nconsole.log(g);\n', "./missing"],
    ["a scoped specifier no package.json declares", 'import { g } from "@acme/util";\nconsole.log(g);\n', "@acme/util"],
    ["a jsr: specifier", 'import { g } from "jsr:@std/path";\nconsole.log(g);\n', "jsr:@std/path"],
    ["an npm: specifier", 'import { g } from "npm:left-pad";\nconsole.log(g);\n', "npm:left-pad"],
    ["a re-export", 'export { g } from "left-pad";\n', "left-pad"],
    ["a require of a string literal", 'const g = require("left-pad");\nconsole.log(g);\n', "left-pad"],
    ["an import = require", 'import g = require("left-pad");\nconsole.log(g);\n', "left-pad"],
  ] as const) {
    test(`red: ${form} in the file that registers the handler records the gap`, async () => {
      assertNames(await gaps([file("src/routes.ts", handlerFile(imports))]), "src/routes.ts", specifier);
    });
  }

  test("red: an unresolved import in a module the registering file imports statically records the gap", async () => {
    const found = await gaps([
      file("src/inner.ts", 'import { g } from "pkg/util/g";\nexport const inner = g;\n'),
      file("src/facade.ts", 'export { inner } from "./inner";\n'),
      file("src/routes.ts", handlerFile('import { inner } from "./facade";\nconsole.log(inner);\n')),
    ]);

    assertNames(found, "src/inner.ts", "pkg/util/g");
  });

  test("red: an unresolved import in the file that declares a handler another file registers records the gap", async () => {
    const found = await gaps([
      file("src/users.ts", 'import { g } from "pkg/util/g";\nexport function h(req: unknown, res: unknown): void {\n  console.log(req, res, g);\n}\n'),
      file("src/routes.ts", `import { h } from "./users";\n${APP}app.get("/x", h);\n`),
    ]);

    assertNames(found, "src/users.ts", "pkg/util/g");
  });

  test("red: a handler that is an unresolved import in the registering file is unentered, and that file's imports are still searched", async () => {
    const found = await gaps([file("src/routes.ts", `import { h } from "@acme/handlers";\n${APP}app.get("/x", h);\n`)]);

    assertNames(found, "src/routes.ts", "@acme/handlers");
  });

  test("guard: an import() beside an unentered handler is not recorded, so the dynamic-import counts of unentered handlers stay as they were", async () => {
    const { response } = await runSidecar({
      files: [TSCONFIG, file("src/routes.ts", `${APP}app.get("/x", (req: unknown, res: unknown) => {});\nexport const lazy = import("./other");\n`)],
    });

    assert.deepEqual(
      (response.coverage.diagnostics ?? []).filter((d) => d.code === "ts_reachability_dynamic_import_gap"),
      [],
    );
  });

  test("red: a package declared only by a package.json off the importing file's chain is not established", async () => {
    const found = await gaps([
      file("src/other/package.json", JSON.stringify({ dependencies: { "left-pad": "1.0.0" } })),
      file("src/routes.ts", handlerFile('import { g } from "left-pad";\nconsole.log(g);\n')),
    ]);

    assertNames(found, "src/routes.ts", "left-pad");
  });

  for (const [form, manifest, specifier] of [
    ["a dependency", { dependencies: { "left-pad": "1" } }, "left-pad"],
    ["a devDependency", { devDependencies: { "left-pad": "1" } }, "left-pad"],
    ["a peerDependency", { peerDependencies: { "left-pad": "1" } }, "left-pad"],
    ["an optionalDependency", { optionalDependencies: { "left-pad": "1" } }, "left-pad"],
    ["a subpath of a dependency", { dependencies: { "left-pad": "1" } }, "left-pad/lib/g"],
    ["a scoped dependency", { dependencies: { "@acme/util": "1" } }, "@acme/util"],
    ["a subpath of a scoped dependency", { dependencies: { "@acme/util": "1" } }, "@acme/util/lib/g"],
    ["a package declared by its @types package", { devDependencies: { "@types/left-pad": "1" } }, "left-pad"],
    ["a scoped package declared by its @types package", { devDependencies: { "@types/acme__util": "1" } }, "@acme/util"],
  ] as const) {
    test(`guard: ${form} is established and records no gap`, async () => {
      const found = await gaps([
        file("package.json", JSON.stringify(manifest)),
        file("src/routes.ts", handlerFile(`import { g } from "${specifier}";\nconsole.log(g);\n`)),
      ]);

      assert.deepEqual(found, []);
    });
  }

  test("guard: a package.json between the importing file and the root declares for it", async () => {
    const found = await gaps([
      file("src/package.json", JSON.stringify({ dependencies: { "left-pad": "1" } })),
      file("src/routes.ts", handlerFile('import { g } from "left-pad";\nconsole.log(g);\n')),
    ]);

    assert.deepEqual(found, []);
  });

  for (const specifier of ["node:fs", "node:test", "fs", "fs/promises", "path/posix", "node:path", "bun:sqlite", "bun:test"]) {
    test(`guard: ${specifier} is a built-in module and records no gap`, async () => {
      const found = await gaps([file("src/routes.ts", handlerFile(`import * as g from "${specifier}";\nconsole.log(g);\n`))]);

      assert.deepEqual(found, []);
    });
  }

  for (const specifier of ["test", "sqlite", "left-pad", "fs/other", "bun", "node"]) {
    test(`red: ${specifier} is not a built-in module without its prefix, or at all, and records the gap`, async () => {
      assertNames(await gaps([file("src/routes.ts", handlerFile(`import * as g from "${specifier}";\nconsole.log(g);\n`))]), "src/routes.ts", specifier);
    });
  }

  for (const [form, imports] of [
    ["import type", 'import type { G } from "pkg/util/g";\nexport type { G };\n'],
    ["a default import type", 'import type G from "pkg/util/g";\nexport type { G };\n'],
    ["export type from", 'export type { G } from "pkg/util/g";\n'],
    ["export type star", 'export type * from "pkg/util/g";\n'],
    ["a clause whose every specifier is marked type", 'import { type G } from "pkg/util/g";\nexport type { G };\n'],
    ["import type = require", 'import type G = require("pkg/util/g");\nexport type { G };\n'],
  ] as const) {
    test(`guard: an unresolved ${form} carries no call and records no gap`, async () => {
      const found = await gaps([file("src/routes.ts", handlerFile(imports))]);

      assert.deepEqual(found, []);
    });
  }

  test("guard: an unresolved import in a file the handler does not reach records no gap", async () => {
    const found = await gaps([
      file("src/unrelated.ts", 'import { g } from "pkg/util/g";\nexport const unrelated = g;\n'),
      file("src/routes.ts", handlerFile("")),
    ]);

    assert.deepEqual(found, []);
  });

  test("guard: a relative import that resolves is followed and records no gap", async () => {
    const found = await gaps([
      file("src/g.ts", "export const g = 1;\n"),
      file("src/routes.ts", handlerFile('import { g } from "./g";\nconsole.log(g);\n')),
    ]);

    assert.deepEqual(found, []);
  });

  test("guard: a project with no route registration records no gap, whatever it imports", async () => {
    const found = await gaps([file("src/a.ts", 'import { g } from "pkg/util/g";\nexport const a = g;\n')]);

    assert.deepEqual(found, []);
  });

  test("red: each unresolved import in the covered code is one gap of its own", async () => {
    const found = await gaps([
      file("src/other.ts", 'import { o } from "pkg/util/o";\nexport const other = o;\n'),
      file("src/routes.ts", handlerFile('import { g } from "pkg/util/g";\nimport { other } from "./other";\nconsole.log(g, other);\n')),
    ]);

    assert.deepEqual(
      found.map((d) => d.path).sort(),
      ["src/other.ts", "src/routes.ts"],
    );
  });
});
