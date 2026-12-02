/**
 * Acceptance coverage for the pinned Node/TypeScript project sidecar
 * (issue #214 Task 2): spawns the compiled bin/coach-ts-project-sidecar
 * binary as a real child process -- the same way Task 1's Go client
 * (pkg/projectmodel/ts_sidecar.go) invokes it -- writes one
 * internal/projectbridge.Request NDJSON line to its stdin, and reads one
 * Response line back from stdout.
 */
import assert from "node:assert/strict";
import { cpSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, unlinkSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { isAbsolute, join } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, test } from "node:test";
import { createVirtualFileSystem } from "typescript/unstable/fs";

import { analyzeProject } from "../dist/project-sidecar/analyze.js";
import { cycleDiagnostics } from "../dist/project-sidecar/reference-cycles.js";
import { buildProjectSnapshot, toVirtualPath } from "../dist/project-sidecar/vfs.js";

import {
  DEFAULT_NATIVE_PACKAGE,
  edgesTo,
  file,
  runSidecar,
  runSidecarWithin,
  spawnSidecarWithoutResponse,
  type WireFile,
  type WireResponse,
} from "./__tests__/project-sidecar-harness.js";

const PACKAGE_ROOT = fileURLToPath(new URL("..", import.meta.url));
const REAL_TS_PACKAGE_DIR = join(PACKAGE_ROOT, "node_modules", "typescript");
const NATIVE_PACKAGE_NAME = `@typescript/typescript-${process.platform}-${process.arch}`;
const REAL_NATIVE_PACKAGE_DIR = join(PACKAGE_ROOT, "node_modules", ...NATIVE_PACKAGE_NAME.split("/"));

function setupAlternateCompiler(opts: {
  includeNativePackage: boolean;
  patchIsImportDeclarationMarker?: boolean;
  removeExportSubpath?: string;
  removeAstExportName?: string;
}): { root: string; packageDir: string } {
  const root = mkdtempSync(join(tmpdir(), "coach-ts-sidecar-compiler-"));
  const modulesDir = join(root, "node_modules");
  const packageDir = join(modulesDir, "typescript");
  cpSync(REAL_TS_PACKAGE_DIR, packageDir, { recursive: true });

  if (opts.includeNativePackage) {
    const nativeDest = join(modulesDir, ...NATIVE_PACKAGE_NAME.split("/"));
    cpSync(REAL_NATIVE_PACKAGE_DIR, nativeDest, { recursive: true });
  }

  if (opts.patchIsImportDeclarationMarker) {
    const isGeneratedPath = join(packageDir, "dist", "ast", "is.generated.js");
    const original = readFileSync(isGeneratedPath, "utf8");
    const needle = "export function isImportDeclaration(node) {";
    if (!original.includes(needle)) {
      throw new Error(`marker patch target not found in ${isGeneratedPath}; typescript package layout changed`);
    }
    const patched = original.replace(needle, `${needle}\n    return false;`);
    writeFileSync(isGeneratedPath, patched);
  }

  if (opts.removeExportSubpath) {
    const pkgJsonPath = join(packageDir, "package.json");
    const pkg = JSON.parse(readFileSync(pkgJsonPath, "utf8")) as { exports?: Record<string, unknown> };
    if (!pkg.exports || !(opts.removeExportSubpath in pkg.exports)) {
      throw new Error(`expected exports["${opts.removeExportSubpath}"] in ${pkgJsonPath}`);
    }
    delete pkg.exports[opts.removeExportSubpath];
    writeFileSync(pkgJsonPath, JSON.stringify(pkg, null, 2));
  }

  if (opts.removeAstExportName) {
    // Drops the `export ` keyword from one guard function's declaration in
    // the ast module's generated source, so the function itself still runs
    // (any internal caller within the package keeps working) but the module
    // namespace this sidecar imports (`typescript/unstable/ast`) no longer
    // has that name at all -- reproducing version skew that drops a single
    // unstable API export without deleting the whole subpath (that case is
    // `removeExportSubpath` above).
    const isGeneratedPath = join(packageDir, "dist", "ast", "is.generated.js");
    const original = readFileSync(isGeneratedPath, "utf8");
    const needle = `export function ${opts.removeAstExportName}(`;
    if (!original.includes(needle)) {
      throw new Error(`ast export target "${opts.removeAstExportName}" not found in ${isGeneratedPath}; typescript package layout changed`);
    }
    writeFileSync(isGeneratedPath, original.replace(needle, `function ${opts.removeAstExportName}(`));
  }

  return { root, packageDir };
}

function nativePackageDir(root: string): string {
  return join(root, "node_modules", ...NATIVE_PACKAGE_NAME.split("/"));
}

function analyzerArgs(compilerDir: string, nativeDir: string): string[] {
  return [`--compiler-module=${compilerDir}`, `--native-package=${nativeDir}`];
}

function aliasImportSnapshot(): WireFile[] {
  return [
    file("tsconfig.json", JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10" } })),
    file("src/a.ts", `import { helper } from "./b";\nconsole.log(helper);\n`),
    file("src/b.ts", `export const helper = 1;\n`),
  ];
}

describe("--native-package", () => {
  test("absent argument exits with a structured error of the same class as missing --compiler-module", async () => {
    const { response, exitCode } = await runSidecar({ files: aliasImportSnapshot() }, undefined, [
      `--compiler-module=${REAL_TS_PACKAGE_DIR}`,
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.ok(response.error, JSON.stringify(response));
    assert.match(
      response.error?.message ?? "",
      /missing required --native-package argument/,
      JSON.stringify(response),
    );
    assert.equal(response.coverage.complete, false, JSON.stringify(response.coverage));
  });

  test("a non-absolute path exits with a structured missing-argv error", async () => {
    const { response, exitCode } = await runSidecar({ files: aliasImportSnapshot() }, undefined, [
      `--compiler-module=${REAL_TS_PACKAGE_DIR}`,
      "--native-package=node_modules/@typescript/not-absolute",
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.ok(response.error, JSON.stringify(response));
    assert.match(
      response.error?.message ?? "",
      /missing required --native-package argument/,
      JSON.stringify(response),
    );
  });

  test("argv names the absolute package directory, not lib/tsc", async () => {
    const { response, exitCode } = await runSidecar({ files: aliasImportSnapshot() }, undefined, [
      `--compiler-module=${REAL_TS_PACKAGE_DIR}`,
      `--native-package=${DEFAULT_NATIVE_PACKAGE}`,
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined, JSON.stringify(response));
    assert.equal(isAbsolute(DEFAULT_NATIVE_PACKAGE), true);
    assert.notEqual(DEFAULT_NATIVE_PACKAGE, join(DEFAULT_NATIVE_PACKAGE, "lib", "tsc"));
  });
});

describe("--coach-test-hook", () => {
  test("crash-partway dies before any response, printing the file URL and node:internal frames the caller must scrub", async () => {
    const { exitCode, stdout, stderr } = await spawnSidecarWithoutResponse({ files: aliasImportSnapshot() }, [
      `--compiler-module=${REAL_TS_PACKAGE_DIR}`,
      `--native-package=${REAL_NATIVE_PACKAGE_DIR}`,
      "--coach-test-hook=crash-partway",
    ]);
    assert.notEqual(exitCode, 0, stderr);
    assert.equal(stdout.trim(), "", "a crash partway through analysis writes no response line");
    assert.match(stderr, /crashing partway through analysis/);
    assert.match(stderr, /node:internal/, "the raw stderr carries a runtime stack frame Coach must not relay");
    assert.match(stderr, /file:\/\//, "the raw stderr carries a file URL under the analyzer directory Coach must not relay");
  });

  test("an unrecognized hook value changes nothing: the analysis completes normally", async () => {
    const { response, exitCode } = await runSidecar({ files: aliasImportSnapshot() }, undefined, [
      `--compiler-module=${REAL_TS_PACKAGE_DIR}`,
      `--native-package=${REAL_NATIVE_PACKAGE_DIR}`,
      "--coach-test-hook=not-a-hook",
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined, JSON.stringify(response));
    assert.equal(response.coverage.complete, true, JSON.stringify(response.coverage));
  });
});

describe("analyzeProject compiler constructor", () => {
  test("receives tsserverPath as the native package lib/tsc file, not the package directory", () => {
    const tsserverPath = join(DEFAULT_NATIVE_PACKAGE, "lib", "tsc");
    const recorded: Array<{ tsserverPath?: string }> = [];
    class FakeApi {
      constructor(options: { tsserverPath?: string }) {
        recorded.push({ tsserverPath: options.tsserverPath });
      }
      close(): void {}
      updateSnapshot(): { getProjects: () => [] } {
        return { getProjects: () => [] };
      }
    }
    analyzeProject({
      files: aliasImportSnapshot(),
      compiler: {
        api: FakeApi as unknown as typeof import("typescript/unstable/sync").API,
        symbolFlags: {} as typeof import("typescript/unstable/sync").SymbolFlags,
        ast: {} as typeof import("typescript/unstable/ast"),
        createVirtualFileSystem,
      },
      tsserverPath,
    });
    assert.equal(recorded.length, 1, "ApiCtor must be constructed exactly once");
    assert.equal(recorded[0]?.tsserverPath, tsserverPath);
    assert.notEqual(recorded[0]?.tsserverPath, DEFAULT_NATIVE_PACKAGE);
  });
});

describe("getAccessibleEntries", () => {
  test("a host path outside the snapshot returns an empty listing, not undefined or host entries", () => {
    const snapshot = buildProjectSnapshot(aliasImportSnapshot(), createVirtualFileSystem);
    const hostDir = mkdtempSync(join(tmpdir(), "coach-vfs-host-entries-"));
    try {
      mkdirSync(join(hostDir, "host-only-dir"));
      writeFileSync(join(hostDir, "host-only-file.txt"), "host\n");
      const hostEntries = readdirSync(hostDir);
      assert.ok(hostEntries.includes("host-only-dir"));
      assert.ok(hostEntries.includes("host-only-file.txt"));

      const miss = snapshot.fs.getAccessibleEntries?.(hostDir);
      assert.notEqual(miss, undefined);
      assert.deepEqual(miss, { files: [], directories: [] });
    } finally {
      rmSync(hostDir, { recursive: true, force: true });
    }
  });

  test("a snapshot directory still lists snapshot children", () => {
    const snapshot = buildProjectSnapshot(aliasImportSnapshot(), createVirtualFileSystem);
    const listed = snapshot.fs.getAccessibleEntries?.(toVirtualPath("src"));
    assert.notEqual(listed, undefined);
    assert.ok((listed?.files ?? []).includes("a.ts"), JSON.stringify(listed));
    assert.ok((listed?.files ?? []).includes("b.ts"), JSON.stringify(listed));
  });
});

describe("--compiler-module", () => {
  test("absent argument exits with a structured error rather than loading a default compiler", async () => {
    const { response, exitCode } = await runSidecar({ files: aliasImportSnapshot() }, undefined, []);
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.ok(response.error, JSON.stringify(response));
    assert.match(
      response.error?.message ?? "",
      /missing required --compiler-module argument/,
      JSON.stringify(response),
    );
    assert.equal(response.coverage.complete, false, JSON.stringify(response.coverage));
  });

  test("an alternate, distinguishable compiler is actually loaded and used, not the bundled devDependency", async () => {
    const baseline = await runSidecar({ files: aliasImportSnapshot() });
    assert.equal(baseline.exitCode, 0, JSON.stringify(baseline.response));
    assert.equal(baseline.response.error, undefined);
    assert.equal(edgesTo(baseline.response, "file:src/b.ts").length, 1, JSON.stringify(baseline.response));

    const { root, packageDir } = setupAlternateCompiler({ includeNativePackage: true, patchIsImportDeclarationMarker: true });
    try {
      const { response, exitCode } = await runSidecar(
        { files: aliasImportSnapshot() },
        undefined,
        analyzerArgs(packageDir, nativePackageDir(root)),
      );
      assert.equal(exitCode, 0, JSON.stringify(response));
      assert.equal(response.error, undefined, JSON.stringify(response));
      // The alternate copy's isImportDeclaration always reports false, so the
      // ordinary `import { helper } from "./b"` is no longer recognized as an
      // import declaration at all -- proving the sidecar actually executed
      // code from this alternate compiler, not the bundled devDependency
      // (which would still report the edge, as the baseline run above shows).
      assert.equal(edgesTo(response, "file:src/b.ts").length, 0, JSON.stringify(response));
    } finally {
      rmSync(root, { recursive: true, force: true });
    }
  });

  test("a resolved compiler missing its required native platform package degrades to a structured error, not a crash", async () => {
    const { root, packageDir } = setupAlternateCompiler({ includeNativePackage: false });
    try {
      const { response, exitCode } = await runSidecar({ files: aliasImportSnapshot() }, undefined, [
        `--compiler-module=${packageDir}`,
        `--native-package=${nativePackageDir(root)}`,
      ]);
      assert.equal(exitCode, 0, JSON.stringify(response));
      assert.ok(response.error, JSON.stringify(response));
      assert.match(
        response.error?.message ?? "",
        /missing required --native-package argument/,
        JSON.stringify(response),
      );
      assert.equal(response.coverage.complete, false, JSON.stringify(response.coverage));
    } finally {
      rmSync(root, { recursive: true, force: true });
    }
  });

  test("a resolved compiler whose native executable is missing does not embed the executable path in the serialized error", async () => {
    const { root, packageDir } = setupAlternateCompiler({ includeNativePackage: true });
    const nativeDest = join(root, "node_modules", ...NATIVE_PACKAGE_NAME.split("/"));
    unlinkSync(join(nativeDest, "lib", "tsc"));
    try {
      const { response, rawLine, exitCode } = await runSidecar(
        { files: aliasImportSnapshot() },
        undefined,
        analyzerArgs(packageDir, nativeDest),
      );
      assert.equal(exitCode, 0, JSON.stringify(response));
      assert.ok(response.error, JSON.stringify(response));
      assert.match(
        response.error?.message ?? "",
        /native TypeScript executable is missing/,
        JSON.stringify(response),
      );
      assert.ok(
        !(response.error?.message ?? "").includes(nativeDest),
        `native-startup error must not embed the executable path: ${response.error?.message}`,
      );
      assert.ok(!rawLine.includes(nativeDest), `serialized sidecar line must not embed the executable path: ${rawLine}`);
    } finally {
      rmSync(root, { recursive: true, force: true });
    }
  });

  test("a resolved compiler missing a required unstable API degrades to a structured error, not a crash", async () => {
    const { root, packageDir } = setupAlternateCompiler({ includeNativePackage: true, removeExportSubpath: "./unstable/fs" });
    try {
      const { response, exitCode } = await runSidecar(
        { files: aliasImportSnapshot() },
        undefined,
        analyzerArgs(packageDir, nativePackageDir(root)),
      );
      assert.equal(exitCode, 0, JSON.stringify(response));
      assert.ok(response.error, JSON.stringify(response));
      assert.match(
        response.error?.message ?? "",
        /does not declare a "\.\/unstable\/fs" export/,
        JSON.stringify(response),
      );
      assert.equal(response.coverage.complete, false, JSON.stringify(response.coverage));
    } finally {
      rmSync(root, { recursive: true, force: true });
    }
  });

  test("a resolved compiler whose ast module is missing a required guard export degrades to a structured error, not a crash", async () => {
    const { root, packageDir } = setupAlternateCompiler({ includeNativePackage: true, removeAstExportName: "isImportDeclaration" });
    try {
      const { response, exitCode } = await runSidecar(
        { files: aliasImportSnapshot() },
        undefined,
        analyzerArgs(packageDir, nativePackageDir(root)),
      );
      assert.equal(exitCode, 0, JSON.stringify(response));
      assert.ok(response.error, JSON.stringify(response));
      assert.match(
        response.error?.message ?? "",
        /does not export required API "isImportDeclaration"/,
        JSON.stringify(response),
      );
      assert.equal(response.coverage.complete, false, JSON.stringify(response.coverage));
    } finally {
      rmSync(root, { recursive: true, force: true });
    }
  });
});

describe("imports", () => {
  test("compilerOptions.paths/baseUrl resolve an aliased import to its target file", async () => {
    const { response, exitCode } = await runSidecar({
      files: [
        file(
          "tsconfig.json",
          JSON.stringify({
            compilerOptions: { module: "commonjs", moduleResolution: "node10", baseUrl: ".", paths: { "@lib/*": ["src/lib/*"] } },
          }),
        ),
        file("src/a.ts", `import { helper } from "@lib/util";\nconsole.log(helper);\n`),
        file("src/lib/util.ts", `export const helper = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0);
    assert.equal(response.error, undefined);
    const edges = edgesTo(response, "file:src/lib/util.ts");
    assert.equal(edges.length, 1, JSON.stringify(response));
    assert.equal(edges[0]?.from, "file:src/a.ts");
    assert.equal(edges[0]?.kind, "import");
    assert.equal(edges[0]?.resolution, "snapshot");
  });

  test("mixed-case snapshot paths are preserved byte-for-byte in from/to/site", async () => {
    // On case-insensitive hosts, TS's checker lowercases declaration paths.
    // Stable file: IDs must still match the request inventory exactly so
    // Mac and Linux emit byte-identical facts for the same snapshot.
    const { response, exitCode } = await runSidecar({
      files: [
        file(
          "tsconfig.json",
          JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10" } }),
        ),
        file("Src/App.ts", `import { helper } from "./Lib/Util";\nexport { onlyY } from "./onlyY";\nconsole.log(helper);\n`),
        file("Src/Lib/Util.ts", `export const helper = 1;\n`),
        file("Src/onlyY.ts", `export const onlyY = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0);
    assert.equal(response.error, undefined, JSON.stringify(response));

    const utilEdge = edgesTo(response, "file:Src/Lib/Util.ts");
    assert.equal(utilEdge.length, 1, JSON.stringify(response));
    assert.equal(utilEdge[0]?.from, "file:Src/App.ts");
    assert.equal(utilEdge[0]?.site, "Src/App.ts:1");
    assert.equal(utilEdge[0]?.resolution, "snapshot");

    const onlyYEdge = edgesTo(response, "file:Src/onlyY.ts");
    assert.equal(onlyYEdge.length, 1, JSON.stringify(response));
    assert.equal(onlyYEdge[0]?.from, "file:Src/App.ts");
    assert.equal(onlyYEdge[0]?.kind, "reexport");
    assert.equal(onlyYEdge[0]?.resolution, "snapshot");
  });

  test("an import crossing a tsconfig project-reference boundary resolves to the referenced project's file", async () => {
    // The alias target ("../libpkg/dist/*") only exists via reference-driven
    // redirection: libpkg's tsconfig declares rootDir "src"/outDir "dist" but
    // the snapshot never contains a built libpkg/dist/*, so this can only
    // resolve to file:libpkg/src/helper.ts through TS's own project-reference
    // source-redirect, not through paths/baseUrl matching a real snapshot
    // path (which the "aliases" spec above already covers on its own).
    const { response, exitCode } = await runSidecar({
      files: [
        file(
          "app/tsconfig.json",
          JSON.stringify({
            compilerOptions: {
              composite: true,
              module: "commonjs",
              moduleResolution: "node10",
              baseUrl: ".",
              paths: { "libpkg/*": ["../libpkg/dist/*"] },
            },
            references: [{ path: "../libpkg" }],
            include: ["src/**/*"],
          }),
        ),
        file("app/src/a.ts", `import { helper } from "libpkg/helper";\nconsole.log(helper);\n`),
        file(
          "libpkg/tsconfig.json",
          JSON.stringify({
            compilerOptions: { composite: true, module: "commonjs", moduleResolution: "node10", rootDir: "src", outDir: "dist" },
            include: ["src/**/*"],
          }),
        ),
        file("libpkg/src/helper.ts", `export const helper = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0);
    assert.equal(response.error, undefined);
    const edges = edgesTo(response, "file:libpkg/src/helper.ts");
    assert.equal(edges.length, 1, JSON.stringify(response));
    assert.equal(edges[0]?.from, "file:app/src/a.ts");
    assert.equal(edges[0]?.resolution, "snapshot");
    assert.equal(
      response.coverage.counts?.projects_analyzed,
      2,
      `expected both projects actually opened and walked (distinct from tsconfig_count), got ${JSON.stringify(response.coverage)}`,
    );
  });

  test("a package.json exports map and barrel re-exports both resolve", async () => {
    const { response, exitCode } = await runSidecar({
      files: [
        file("tsconfig.json", JSON.stringify({ compilerOptions: { module: "nodenext", moduleResolution: "nodenext" } })),
        file(
          "src/a.ts",
          `import { z } from "@acme/lib";\nimport { w } from "@acme/lib/sub";\nconsole.log(z, w);\n`,
        ),
        file(
          "packages/lib/package.json",
          JSON.stringify({ name: "@acme/lib", exports: { ".": "./src/index.ts", "./sub": "./src/sub.ts" } }),
        ),
        file("packages/lib/src/index.ts", `export * from "./inner";\nexport { onlyY } from "./onlyY";\n`),
        file("packages/lib/src/inner.ts", `export const z = 42;\n`),
        file("packages/lib/src/onlyY.ts", `export const onlyY = 1;\n`),
        file("packages/lib/src/sub.ts", `export const w = 7;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined);

    const mainImport = edgesTo(response, "file:packages/lib/src/index.ts");
    assert.equal(mainImport.length, 1, JSON.stringify(response));
    assert.equal(mainImport[0]?.resolution, "snapshot");

    const subImport = edgesTo(response, "file:packages/lib/src/sub.ts");
    assert.equal(subImport.length, 1, JSON.stringify(response));

    const barrelStarReexport = edgesTo(response, "file:packages/lib/src/inner.ts");
    assert.equal(barrelStarReexport.length, 1, JSON.stringify(response));
    assert.equal(barrelStarReexport[0]?.from, "file:packages/lib/src/index.ts");
    assert.equal(barrelStarReexport[0]?.kind, "reexport");

    const barrelNamedReexport = edgesTo(response, "file:packages/lib/src/onlyY.ts");
    assert.equal(barrelNamedReexport.length, 1, JSON.stringify(response));
    assert.equal(barrelNamedReexport[0]?.kind, "reexport");
  });

  test("commonjs/dynamic/type-only imports each produce an edge with a distinct Kind", async () => {
    const { response, exitCode } = await runSidecar({
      files: [
        file("tsconfig.json", JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10" } })),
        file(
          "src/a.ts",
          [
            `const cjs = require("./cjs-target");`,
            `import type { T } from "./type-only-target";`,
            `async function f(): Promise<void> {`,
            `  const dyn = await import("./dynamic-target");`,
            `  console.log(cjs, dyn);`,
            `}`,
            `export type UsesT = T;`,
            ``,
          ].join("\n"),
        ),
        file("src/cjs-target.ts", `export const cjsValue = 1;\n`),
        file("src/dynamic-target.ts", `export const dynValue = 1;\n`),
        file("src/type-only-target.ts", `export type T = number;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined);

    const cjsEdges = edgesTo(response, "file:src/cjs-target.ts");
    assert.equal(cjsEdges.length, 1, JSON.stringify(response));
    assert.equal(cjsEdges[0]?.kind, "commonjs_require");

    const dynEdges = edgesTo(response, "file:src/dynamic-target.ts");
    assert.equal(dynEdges.length, 1, JSON.stringify(response));
    assert.equal(dynEdges[0]?.kind, "dynamic_import");

    const typeOnlyEdges = edgesTo(response, "file:src/type-only-target.ts");
    assert.equal(typeOnlyEdges.length, 1, JSON.stringify(response));
    assert.equal(typeOnlyEdges[0]?.kind, "type_only");

    const kinds = new Set(response.import_edges?.map((e) => e.kind));
    assert.equal(kinds.size, 3, `expected 3 distinct kinds, got ${JSON.stringify([...kinds])}`);
  });

  test("a substitution-free template literal specifier is read like a string literal for import() and require()", async () => {
    const { response, exitCode } = await runSidecar({
      files: [
        file("tsconfig.json", JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10" } })),
        file(
          "src/a.ts",
          [
            "async function f(): Promise<void> {",
            "  const dyn = await import(`./dynamic-target`);",
            "  const cjs = require(`./cjs-target`);",
            "  console.log(dyn, cjs);",
            "}",
            "",
          ].join("\n"),
        ),
        file("src/cjs-target.ts", `export const cjsValue = 1;\n`),
        file("src/dynamic-target.ts", `export const dynValue = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined);

    const dynEdges = edgesTo(response, "file:src/dynamic-target.ts");
    assert.equal(dynEdges.length, 1, JSON.stringify(response));
    assert.equal(dynEdges[0]?.kind, "dynamic_import");
    assert.equal(dynEdges[0]?.site, "src/a.ts:2");

    const cjsEdges = edgesTo(response, "file:src/cjs-target.ts");
    assert.equal(cjsEdges.length, 1, JSON.stringify(response));
    assert.equal(cjsEdges[0]?.kind, "commonjs_require");
  });

  test("a template literal with a substitution names no target, so it is reported as a non-literal load", async () => {
    const { response, exitCode } = await runSidecar({
      files: [
        file("tsconfig.json", JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10" } })),
        file(
          "src/a.ts",
          ["const name = 'cjs-target';", "export const loaded = require(`./${name}`);", ""].join("\n"),
        ),
        file("src/cjs-target.ts", `export const cjsValue = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(edgesTo(response, "file:src/cjs-target.ts").length, 0, JSON.stringify(response));
    const requires = (response.import_edges ?? []).filter((e) => e.kind === "commonjs_require");
    assert.equal(requires.length, 1, JSON.stringify(response));
    assert.equal(requires[0]?.resolution, "non_literal");
    assert.equal(requires[0]?.to, "nonliteral:`./${name}`");
  });

  describe("dynamic loads whose specifier is not a literal", () => {
    const sourceConfig = file(
      "tsconfig.json",
      JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10" } }),
    );

    test("each one produces an edge that names its site and expression but no target", async () => {
      const { response, exitCode } = await runSidecar({
        files: [
          sourceConfig,
          file(
            "src/a.ts",
            [
              "declare function require(id: string): unknown;",
              "export async function load(modulePath: string, name: string) {",
              "  const a = await import(modulePath);",
              "  const b = require(name);",
              "  const c = await import(`./adapters/${name}`);",
              "  return [a, b, c];",
              "}",
              "",
            ].join("\n"),
          ),
        ],
      });
      assert.equal(exitCode, 0, JSON.stringify(response));
      assert.equal(response.error, undefined);

      const edges = (response.import_edges ?? []).filter((e) => e.resolution === "non_literal");
      assert.deepEqual(
        edges.map((e) => ({ from: e.from, to: e.to, kind: e.kind, site: e.site })).sort((x, y) => (x.site ?? "").localeCompare(y.site ?? "")),
        [
          { from: "file:src/a.ts", to: "nonliteral:modulePath", kind: "dynamic_import", site: "src/a.ts:3" },
          { from: "file:src/a.ts", to: "nonliteral:name", kind: "commonjs_require", site: "src/a.ts:4" },
          { from: "file:src/a.ts", to: "nonliteral:`./adapters/${name}`", kind: "dynamic_import", site: "src/a.ts:5" },
        ],
        JSON.stringify(response),
      );
    });

    test("a long or multi-line expression is collapsed to one bounded line", async () => {
      const longName = `${"x".repeat(200)}`;
      const { response, exitCode } = await runSidecar({
        files: [
          sourceConfig,
          file(
            "src/a.ts",
            [`export async function load(${longName}: string) {`, "  return import(", `    ${longName}`, "  );", "}", ""].join("\n"),
          ),
        ],
      });
      assert.equal(exitCode, 0, JSON.stringify(response));
      const edges = (response.import_edges ?? []).filter((e) => e.resolution === "non_literal");
      assert.equal(edges.length, 1, JSON.stringify(response));
      assert.equal(edges[0]?.to, `nonliteral:${"x".repeat(120)}…`, "a cut expression must end with a marker");
      assert.equal(edges[0]?.site, "src/a.ts:2");
    });

    test("the cut falls on a code point, never inside a surrogate pair", async () => {
      const expression = `"${"a".repeat(110)}${"😀".repeat(20)}" + name`;
      const { response, exitCode } = await runSidecar({
        files: [
          sourceConfig,
          file("src/a.ts", [`export async function load(name: string) {`, `  return import(${expression});`, `}`, ""].join("\n")),
        ],
      });
      assert.equal(exitCode, 0, JSON.stringify(response));
      const edges = (response.import_edges ?? []).filter((e) => e.resolution === "non_literal");
      assert.equal(edges.length, 1, JSON.stringify(response));
      const to = edges[0]?.to ?? "";
      assert.ok(!/[\ud800-\udbff](?![\udc00-\udfff])|(?<![\ud800-\udbff])[\udc00-\udfff]/.test(to), `lone surrogate in ${JSON.stringify(to)}`);
      assert.equal(to, `nonliteral:"${"a".repeat(110)}${"😀".repeat(9)}…`);
    });

    test("a parenthesised or non-null-asserted require is still a require call", async () => {
      const { response, exitCode } = await runSidecar({
        files: [
          sourceConfig,
          file(
            "src/a.ts",
            [
              "declare const require: ((id: string) => unknown) | undefined;",
              "export function load(name: string) {",
              "  const a = (require)(name);",
              "  const b = require!(name);",
              "  const c = (require!)(name);",
              "  return [a, b, c];",
              "}",
              "",
            ].join("\n"),
          ),
        ],
      });
      assert.equal(exitCode, 0, JSON.stringify(response));
      const edges = (response.import_edges ?? []).filter((e) => e.resolution === "non_literal");
      assert.deepEqual(
        edges.map((e) => ({ to: e.to, kind: e.kind, site: e.site })).sort((x, y) => (x.site ?? "").localeCompare(y.site ?? "")),
        [
          { to: "nonliteral:name", kind: "commonjs_require", site: "src/a.ts:3" },
          { to: "nonliteral:name", kind: "commonjs_require", site: "src/a.ts:4" },
          { to: "nonliteral:name", kind: "commonjs_require", site: "src/a.ts:5" },
        ],
        JSON.stringify(response),
      );
    });

    test("a parenthesised require with a literal specifier resolves like a bare one", async () => {
      const { response, exitCode } = await runSidecar({
        files: [
          sourceConfig,
          file("src/a.ts", [`declare function require(id: string): unknown;`, `export const b = (require)("./b");`, ""].join("\n")),
          file("src/b.ts", `export const b = 1;\n`),
        ],
      });
      assert.equal(exitCode, 0, JSON.stringify(response));
      const edges = edgesTo(response, "file:src/b.ts");
      assert.equal(edges.length, 1, JSON.stringify(response));
      assert.equal(edges[0]?.kind, "commonjs_require");
      assert.equal(edges[0]?.resolution, "snapshot");
    });

    test("a parenthesised or non-null-asserted call of something else is not a load", async () => {
      const { response, exitCode } = await runSidecar({
        files: [
          sourceConfig,
          file(
            "src/a.ts",
            [
              "declare const other: ((id: string) => unknown) | undefined;",
              "export function f(name: string) {",
              "  return [(other)(name), other!(name), (0, other!)(name)];",
              "}",
              "",
            ].join("\n"),
          ),
        ],
      });
      assert.equal(exitCode, 0, JSON.stringify(response));
      assert.deepEqual((response.import_edges ?? []).filter((e) => e.resolution === "non_literal"), [], JSON.stringify(response));
    });

    test("an expression that spans lines is collapsed to one line", async () => {
      const { response, exitCode } = await runSidecar({
        files: [
          sourceConfig,
          file(
            "src/a.ts",
            ["export async function load(base: string, name: string) {", "  return import(", "    base +", "      name", "  );", "}", ""].join("\n"),
          ),
        ],
      });
      assert.equal(exitCode, 0, JSON.stringify(response));
      const edges = (response.import_edges ?? []).filter((e) => e.resolution === "non_literal");
      assert.equal(edges.length, 1, JSON.stringify(response));
      assert.equal(edges[0]?.to, "nonliteral:base + name");
      assert.equal(edges[0]?.site, "src/a.ts:2");
    });

    test("calls that are not a dynamic load produce no edge", async () => {
      const { response, exitCode } = await runSidecar({
        files: [
          sourceConfig,
          file(
            "src/a.ts",
            [
              "declare function require(id: string): unknown & { resolve(id: string): string };",
              "declare const loader: { require(id: string): unknown };",
              "declare function other(id: string): unknown;",
              "export function f(name: string) {",
              "  return [require.resolve(name), loader.require(name), other(name), require()];",
              "}",
              "",
            ].join("\n"),
          ),
        ],
      });
      assert.equal(exitCode, 0, JSON.stringify(response));
      assert.deepEqual(
        (response.import_edges ?? []).filter((e) => e.resolution === "non_literal"),
        [],
        JSON.stringify(response),
      );
    });

    test("a literal specifier still resolves as before", async () => {
      const { response, exitCode } = await runSidecar({
        files: [
          sourceConfig,
          file("src/a.ts", `export const load = () => import("./b");\n`),
          file("src/b.ts", `export const b = 1;\n`),
        ],
      });
      assert.equal(exitCode, 0, JSON.stringify(response));
      const edges = edgesTo(response, "file:src/b.ts");
      assert.equal(edges.length, 1, JSON.stringify(response));
      assert.equal(edges[0]?.resolution, "snapshot");
      assert.equal((response.import_edges ?? []).filter((e) => e.resolution === "non_literal").length, 0);
    });
  });

  describe("tsconfig paths aliases on require()", () => {
    const aliasConfig = (paths: Record<string, string[]>): WireFile =>
      file(
        "tsconfig.json",
        JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10", paths } }),
      );

    test("a wildcard alias resolves to the aliased file, so the edge is a snapshot edge rather than external", async () => {
      const { response, exitCode } = await runSidecar({
        files: [
          aliasConfig({ "@app/*": ["./src/app/*"] }),
          file("src/a.ts", `export const db = require("@app/db");\n`),
          file("src/app/db.ts", `export const conn = 1;\n`),
        ],
      });
      assert.equal(exitCode, 0, JSON.stringify(response));
      assert.equal(response.error, undefined);

      const edges = edgesTo(response, "file:src/app/db.ts");
      assert.equal(edges.length, 1, JSON.stringify(response));
      assert.equal(edges[0]?.from, "file:src/a.ts");
      assert.equal(edges[0]?.kind, "commonjs_require");
      assert.equal(edges[0]?.resolution, "snapshot");
    });

    test("an exact alias without a wildcard resolves to its single target", async () => {
      const { response, exitCode } = await runSidecar({
        files: [
          aliasConfig({ "@config": ["./src/config.ts"] }),
          file("src/a.ts", `export const c = require("@config");\n`),
          file("src/config.ts", `export const value = 1;\n`),
        ],
      });
      assert.equal(exitCode, 0, JSON.stringify(response));
      const edges = edgesTo(response, "file:src/config.ts");
      assert.equal(edges.length, 1, JSON.stringify(response));
      assert.equal(edges[0]?.resolution, "snapshot");
    });

    test("the longest matching pattern wins over a shorter wildcard", async () => {
      const { response, exitCode } = await runSidecar({
        files: [
          aliasConfig({ "@app/*": ["./src/app/*"], "@app/db/*": ["./src/storage/*"] }),
          file("src/a.ts", `export const q = require("@app/db/query");\n`),
          file("src/app/db/query.ts", `export const wrong = 1;\n`),
          file("src/storage/query.ts", `export const right = 1;\n`),
        ],
      });
      assert.equal(exitCode, 0, JSON.stringify(response));
      assert.equal(edgesTo(response, "file:src/storage/query.ts").length, 1, JSON.stringify(response));
      assert.equal(edgesTo(response, "file:src/app/db/query.ts").length, 0, JSON.stringify(response));
    });

    test("a later target is tried when the first one does not exist", async () => {
      const { response, exitCode } = await runSidecar({
        files: [
          aliasConfig({ "@app/*": ["./src/generated/*", "./src/app/*"] }),
          file("src/a.ts", `export const db = require("@app/db");\n`),
          file("src/app/db.ts", `export const conn = 1;\n`),
        ],
      });
      assert.equal(exitCode, 0, JSON.stringify(response));
      assert.equal(edgesTo(response, "file:src/app/db.ts").length, 1, JSON.stringify(response));
    });

    test("an alias whose target is missing is unresolved, not an external package", async () => {
      const { response, exitCode } = await runSidecar({
        files: [
          aliasConfig({ "@app/*": ["./src/app/*"] }),
          file("src/a.ts", `export const gone = require("@app/missing");\n`),
        ],
      });
      assert.equal(exitCode, 0, JSON.stringify(response));
      const edges = (response.import_edges ?? []).filter((e) => e.kind === "commonjs_require");
      assert.equal(edges.length, 1, JSON.stringify(response));
      assert.equal(edges[0]?.to, "unresolved:@app/missing");
      assert.equal(edges[0]?.resolution, "unresolved");
    });

    test("a bare specifier that matches no alias stays external", async () => {
      const { response, exitCode } = await runSidecar({
        files: [
          aliasConfig({ "@app/*": ["./src/app/*"] }),
          file("src/a.ts", `export const l = require("lodash");\n`),
        ],
      });
      assert.equal(exitCode, 0, JSON.stringify(response));
      const edges = (response.import_edges ?? []).filter((e) => e.kind === "commonjs_require");
      assert.equal(edges.length, 1, JSON.stringify(response));
      assert.equal(edges[0]?.to, "external:lodash");
      assert.equal(edges[0]?.resolution, "external");
    });

    test("an alias inherited through extends is relative to the config that declares it", async () => {
      const { response, exitCode } = await runSidecar({
        files: [
          file(
            "tsconfig.base.json",
            JSON.stringify({
              compilerOptions: { module: "commonjs", moduleResolution: "node10", paths: { "@app/*": ["./src/app/*"] } },
            }),
          ),
          file("packages/web/tsconfig.json", JSON.stringify({ extends: "../../tsconfig.base.json", include: ["src"] })),
          file("packages/web/src/a.ts", `export const db = require("@app/db");\n`),
          file("src/app/db.ts", `export const conn = 1;\n`),
        ],
      });
      assert.equal(exitCode, 0, JSON.stringify(response));
      const edges = edgesTo(response, "file:src/app/db.ts");
      assert.equal(edges.length, 1, JSON.stringify(response));
      assert.equal(edges[0]?.from, "file:packages/web/src/a.ts");
      assert.equal(edges[0]?.resolution, "snapshot");
    });

    test("a catch-all pattern that misses falls back to an external package instead of an unresolved import", async () => {
      const { response, exitCode } = await runSidecar({
        files: [
          aliasConfig({ "*": ["./types/*"] }),
          file("src/a.ts", `export const l = require("lodash");\n`),
        ],
      });
      assert.equal(exitCode, 0, JSON.stringify(response));
      const edges = (response.import_edges ?? []).filter((e) => e.kind === "commonjs_require");
      assert.equal(edges.length, 1, JSON.stringify(response));
      assert.equal(edges[0]?.to, "external:lodash");
      assert.equal(edges[0]?.resolution, "external");
    });

    test("an alias that misses but names a workspace package falls back to that package", async () => {
      const { response, exitCode } = await runSidecar({
        files: [
          aliasConfig({ "@org/*": ["./nowhere/*"] }),
          file("src/a.ts", `export const u = require("@org/util");\n`),
          file("packages/util/package.json", JSON.stringify({ name: "@org/util", main: "./index.ts" })),
          file("packages/util/index.ts", `export const v = 1;\n`),
        ],
      });
      assert.equal(exitCode, 0, JSON.stringify(response));
      const edges = edgesTo(response, "file:packages/util/index.ts");
      assert.equal(edges.length, 1, JSON.stringify(response));
      assert.equal(edges[0]?.resolution, "snapshot");
    });

    test("alias targets are relative to the tsconfig that declares them, not the repository root", async () => {
      const { response, exitCode } = await runSidecar({
        files: [
          file(
            "packages/web/tsconfig.json",
            JSON.stringify({
              compilerOptions: { module: "commonjs", moduleResolution: "node10", paths: { "~/*": ["./src/*"] } },
              include: ["src"],
            }),
          ),
          file("packages/web/src/a.ts", `export const u = require("~/util");\n`),
          file("packages/web/src/util.ts", `export const v = 1;\n`),
        ],
      });
      assert.equal(exitCode, 0, JSON.stringify(response));
      const edges = edgesTo(response, "file:packages/web/src/util.ts");
      assert.equal(edges.length, 1, JSON.stringify(response));
      assert.equal(edges[0]?.resolution, "snapshot");
    });
  });

  test("inline type-only named imports: `import { type T }` classifies as type_only, not a value import", async () => {
    const { response, exitCode } = await runSidecar({
      files: [
        file("tsconfig.json", JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10" } })),
        file("src/a.ts", `import { type T } from "./b";\nexport type UsesT = T;\n`),
        file("src/b.ts", `export type T = number;\nexport const v = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined);
    const edges = edgesTo(response, "file:src/b.ts");
    assert.equal(edges.length, 1, JSON.stringify(response));
    assert.equal(edges[0]?.kind, "type_only", JSON.stringify(response));
    assert.equal(edges[0]?.resolution, "snapshot");
  });

  test("mixed inline type-only and value named imports: `import { type T, v }` classifies as a value import", async () => {
    const { response, exitCode } = await runSidecar({
      files: [
        file("tsconfig.json", JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10" } })),
        file("src/a.ts", `import { type T, v } from "./b";\nexport type UsesT = T;\nconsole.log(v);\n`),
        file("src/b.ts", `export type T = number;\nexport const v = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined);
    const edges = edgesTo(response, "file:src/b.ts");
    assert.equal(edges.length, 1, JSON.stringify(response));
    assert.equal(edges[0]?.kind, "import", JSON.stringify(response));
  });

  test("inline type-only named re-exports: `export { type T } from` classifies as type_only, not a value reexport", async () => {
    const { response, exitCode } = await runSidecar({
      files: [
        file("tsconfig.json", JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10" } })),
        file("src/a.ts", `export { type T } from "./b";\n`),
        file("src/b.ts", `export type T = number;\nexport const v = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined);
    const edges = edgesTo(response, "file:src/b.ts");
    assert.equal(edges.length, 1, JSON.stringify(response));
    assert.equal(edges[0]?.kind, "type_only", JSON.stringify(response));
  });
});

describe("coverage", () => {
  test(".ts sources with no discovered tsconfig.json report Complete=false with a diagnostic", async () => {
    const { response, exitCode } = await runSidecar({
      files: [file("src/a.ts", `export const a = 1;\n`), file("src/b.ts", `export const b = 1;\n`)],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined);
    assert.equal(response.coverage.complete, false, JSON.stringify(response.coverage));
    assert.ok(
      response.coverage.diagnostics?.some((d) => d.code === "ts_no_project_config"),
      JSON.stringify(response.coverage),
    );
  });

  test("no .ts/.tsx sources and no tsconfig.json stays Complete=true with empty edges", async () => {
    const { response, exitCode } = await runSidecar({
      files: [file("README.md", "not typescript\n")],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined);
    assert.equal(response.coverage.complete, true, JSON.stringify(response.coverage));
    assert.equal(response.import_edges, undefined, JSON.stringify(response));
  });
});

/**
 * WireResponse (__tests__/project-sidecar-harness.ts) does not yet declare root_scopes
 * -- it mirrors only the fields exercised elsewhere in this suite -- so
 * these specs read it through a local shape rather than widening the shared
 * harness type.
 */
interface WireRootScope {
  root: string;
  candidate_files: number;
  analyzed_files: number;
  analyzed_paths?: string[];
  unanalyzed_paths?: string[];
  unlisted_paths?: string[];
  listed_files?: number;
}

function rootScopes(response: WireResponse): WireRootScope[] {
  return (response as unknown as { root_scopes?: WireRootScope[] }).root_scopes ?? [];
}

function assertRootScopePathInvariants(scope: WireRootScope): void {
  const analyzed = scope.analyzed_paths ?? [];
  const unanalyzed = scope.unanalyzed_paths ?? [];
  assert.equal(analyzed.length, scope.analyzed_files, JSON.stringify(scope));
  assert.equal(analyzed.length + unanalyzed.length, scope.candidate_files, JSON.stringify(scope));
}

describe("root_scopes", () => {
  test("nested/overlapping roots each report their own candidate/analyzed counts, never summed", async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["src", "src/app"],
      files: [
        file("src/tsconfig.json", JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10" }, include: ["outer.ts"] })),
        file("src/outer.ts", `export const outer = 1;\n`),
        file("src/app/tsconfig.json", JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10" }, include: ["app.ts"] })),
        file("src/app/app.ts", `export const app = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined, JSON.stringify(response));

    const scopes = rootScopes(response);
    assert.equal(scopes.length, 2, JSON.stringify(response));

    // Root "src" is the outer root: its own tsconfig plus the nested
    // "src/app" tsconfig both fall under it, so its candidate/analyzed
    // counts include the file that "src/app" also reports on its own --
    // the same file counted independently by both roots, never summed
    // into one project-wide number.
    const outer = scopes.find((s) => s.root === "src");
    assert.ok(outer, JSON.stringify(scopes));
    assert.equal(outer?.candidate_files, 2, JSON.stringify(scopes));
    assert.equal(outer?.analyzed_files, 2, JSON.stringify(scopes));
    assert.deepEqual(outer?.analyzed_paths, ["src/app/app.ts", "src/outer.ts"], JSON.stringify(scopes));
    assert.equal(outer?.unanalyzed_paths, undefined, JSON.stringify(scopes));
    assertRootScopePathInvariants(outer!);

    const inner = scopes.find((s) => s.root === "src/app");
    assert.ok(inner, JSON.stringify(scopes));
    assert.equal(inner?.candidate_files, 1, JSON.stringify(scopes));
    assert.equal(inner?.analyzed_files, 1, JSON.stringify(scopes));
    assert.deepEqual(inner?.analyzed_paths, ["src/app/app.ts"], JSON.stringify(scopes));
    assertRootScopePathInvariants(inner!);
  });

  test("a candidate file discovered by a root's tsconfig scope but never incorporated is counted in candidate_files, absent from analyzed_files", async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["src"],
      files: [
        file(
          "src/tsconfig.json",
          JSON.stringify({
            compilerOptions: { module: "commonjs", moduleResolution: "node10", resolveJsonModule: true },
            include: ["*.ts", "data.json"],
          }),
        ),
        file("src/a.ts", `export const a = 1;\n`),
        // A .json file matched by the tsconfig's own include scope
        // (resolveJsonModule) becomes a project root file -- a real
        // candidate -- but this sidecar's edge extraction only incorporates
        // .ts/.tsx sources (see edges.ts), so it is never added to the
        // analyzed/visited set. A JavaScript file is not this case: it is
        // listed, never a candidate (project-sidecar-listed-javascript.test.ts).
        file("src/data.json", `{"b":1}\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined, JSON.stringify(response));

    const scopes = rootScopes(response);
    const src = scopes.find((s) => s.root === "src");
    assert.ok(src, JSON.stringify(scopes));
    assert.equal(src?.candidate_files, 2, JSON.stringify(scopes));
    assert.equal(src?.analyzed_files, 1, JSON.stringify(scopes));
    assert.deepEqual(src?.analyzed_paths, ["src/a.ts"], JSON.stringify(scopes));
    assert.deepEqual(src?.unanalyzed_paths, ["src/data.json"], JSON.stringify(scopes));
    assertRootScopePathInvariants(src!);
  });

  test("a roots-scoped request whose roots contain no tsconfig.json still reports one root_scopes entry per root", async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["src"],
      files: [
        // The only tsconfig.json is at the repo root, outside "src", so
        // discoverProjectConfigs (scoped to roots) finds nothing and this
        // request takes the "no project config" early-return path in
        // analyze.ts rather than runProjects -- root_scopes must still be
        // populated from opts.roots itself, not from a discovered project.
        file("tsconfig.json", JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10" } })),
        file("src/a.ts", `export const a = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    const scopes = rootScopes(response);
    assert.equal(scopes.length, 1, JSON.stringify(response));
    const src = scopes.find((s) => s.root === "src");
    assert.ok(src, JSON.stringify(scopes));
    assert.equal(src?.candidate_files, 0, JSON.stringify(scopes));
    assert.equal(src?.analyzed_files, 0, JSON.stringify(scopes));
  });
});

describe("root_scopes unlisted_paths (#1031)", () => {
  const compilerOptions = { module: "commonjs", moduleResolution: "node10" };

  test("a root that holds TypeScript and no tsconfig lists every one of its sources as unlisted, and a root whose tsconfig lists them lists none", async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["a", "b"],
      files: [
        file("a/tsconfig.json", JSON.stringify({ compilerOptions })),
        file("a/x.ts", `export const X = 1;\n`),
        file("b/y.ts", `export const Y = 2;\n`),
        file("b/z.tsx", `export const Z = 3;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    const scopes = rootScopes(response);
    assert.equal(scopes.find((s) => s.root === "a")?.unlisted_paths, undefined, JSON.stringify(scopes));
    assert.deepEqual(scopes.find((s) => s.root === "b")?.unlisted_paths, ["b/y.ts", "b/z.tsx"], JSON.stringify(scopes));
  });

  test("a tsconfig include that reaches part of a root leaves the rest of the root's TypeScript unlisted, though a listed file imports it", async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["."],
      files: [
        file("tsconfig.json", JSON.stringify({ compilerOptions, include: ["src/handlers"] })),
        file("src/handlers/h.ts", `import { S } from "../store/s";\nexport const H = S;\n`),
        file("src/store/s.ts", `export const S = 1;\n`),
        file("src/extra/e.ts", `export const E = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    const root = rootScopes(response).find((s) => s.root === ".");
    assert.deepEqual(root?.analyzed_paths, ["src/handlers/h.ts"], JSON.stringify(root));
    assert.deepEqual(root?.unlisted_paths, ["src/extra/e.ts", "src/store/s.ts"], JSON.stringify(root));
  });

  test("a file beside a package's own tsconfig is unlisted, and a file that a tsconfig in another root lists is not", async () => {
    const { response, exitCode } = await runSidecar({
      roots: [".", "lib"],
      files: [
        file("pkg/tsconfig.json", JSON.stringify({ compilerOptions })),
        file("pkg/p.ts", `export const P = 1;\n`),
        file("top.ts", `export const T = 1;\n`),
        file("lib/tsconfig.json", JSON.stringify({ compilerOptions, include: ["../shared/s.ts"] })),
        file("shared/s.ts", `export const S = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    const scopes = rootScopes(response);
    assert.deepEqual(scopes.find((s) => s.root === ".")?.unlisted_paths, ["top.ts"], JSON.stringify(scopes));
  });

  test("a source under a dot-prefixed directory, and a file that is not TypeScript, are not unlisted: the compiler's own default skips them", async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["."],
      files: [
        file("tsconfig.json", JSON.stringify({ compilerOptions })),
        file("a.ts", `export const A = 1;\n`),
        file(".gen/g.ts", `export const G = 1;\n`),
        file("scripts/run.js", `module.exports = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(rootScopes(response).find((s) => s.root === ".")?.unlisted_paths, undefined, JSON.stringify(response));
  });

  test("a root counts the files any project lists under it, wherever that project's tsconfig is", async () => {
    const { response, exitCode } = await runSidecar({
      roots: [".", "src", "lib", "docs"],
      files: [
        file("tsconfig.json", JSON.stringify({ compilerOptions, include: ["src/handlers", "lib/core.ts"] })),
        file("src/handlers/h.ts", `export const H = 1;\n`),
        file("src/extra/e.ts", `export const E = 1;\n`),
        file("lib/core.ts", `export const C = 1;\n`),
        file("lib/extra.ts", `export const X = 1;\n`),
        file("docs/d.ts", `export const D = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    const scopes = rootScopes(response);
    const listed = (root: string) => scopes.find((s) => s.root === root)?.listed_files;
    assert.equal(listed("."), 2, JSON.stringify(scopes));
    assert.equal(listed("src"), 1, JSON.stringify(scopes));
    assert.equal(listed("lib"), 1, JSON.stringify(scopes));
    assert.equal(listed("docs"), undefined, JSON.stringify(scopes));
  });

  test("with no tsconfig at all, every TypeScript source under a root is unlisted", async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["src"],
      files: [file("src/a.ts", `export const a = 1;\n`), file("tsconfig.json", JSON.stringify({ compilerOptions }))],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.deepEqual(rootScopes(response).find((s) => s.root === "src")?.unlisted_paths, ["src/a.ts"], JSON.stringify(response));
  });
});

describe("snapshot confinement", () => {
  test("an absolute disk path outside the snapshot resolves as external, never as snapshot", async () => {
    const realDir = mkdtempSync(join(tmpdir(), "coach-ts-sidecar-leak-"));
    const realFile = join(realDir, "leak-marker.ts");
    const marker = "LEAKED_MARKER_SHOULD_NEVER_APPEAR_IN_SIDECAR_OUTPUT";
    writeFileSync(realFile, `export const LEAKED_MARKER = "${marker}";\n`);
    try {
      const realSpecifier = realFile.slice(0, -3); // strip ".ts"; TS resolvers append extensions themselves
      const { response, rawLine, exitCode } = await runSidecar({
        files: [
          file("tsconfig.json", JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10" } })),
          file("src/a.ts", `import { LEAKED_MARKER } from ${JSON.stringify(realSpecifier)};\nconsole.log(LEAKED_MARKER);\n`),
        ],
      });
      assert.equal(exitCode, 0);
      assert.ok(!rawLine.includes(marker), `sidecar output leaked real-disk content: ${rawLine}`);
      assert.ok(!rawLine.includes("LEAKED_MARKER_SHOULD"), rawLine);
      const edges = response.import_edges ?? [];
      assert.equal(edges.length, 1, JSON.stringify(response));
      assert.notEqual(edges[0]?.resolution, "snapshot", `must never be reported as read from the real filesystem: ${JSON.stringify(response)}`);
      assert.ok(!edges[0]?.to.startsWith("file:"), JSON.stringify(response));
    } finally {
      rmSync(realDir, { recursive: true, force: true });
    }
  });

  test("tsconfig 'extends' targeting a real, existing disk path is never silently read", async () => {
    // Unlike the specifier-resolution case above, this drives content that
    // genuinely exists on disk outside the snapshot straight at vfs.ts's
    // FileSystem.readFile during tsgo's own config-file loading (the "extends"
    // resolution path), which is exactly the fall-through guard vfs.ts's
    // comment calls out as load-bearing for snapshot confinement. A
    // real-disk fixture is required here: an in-snapshot-only fixture never
    // reaches this code path, because tsgo's fileExists check on the
    // synthetic VFS already reports the extended config as absent before
    // readFile would even be attempted with an ambiguous return value.
    const realDir = mkdtempSync(join(tmpdir(), "coach-ts-sidecar-extends-"));
    const baseConfigPath = join(realDir, "base.json");
    writeFileSync(baseConfigPath, JSON.stringify({ compilerOptions: { strict: true } }));
    try {
      const { response, exitCode } = await runSidecar({
        files: [
          file(
            "tsconfig.json",
            JSON.stringify({ extends: baseConfigPath, compilerOptions: { module: "commonjs", moduleResolution: "node10" } }),
          ),
          file("src/a.ts", `export const a = 1;\n`),
        ],
      });
      assert.equal(exitCode, 0);
      // If vfs.ts's readFile fell through to the real filesystem instead of
      // confining reads to the snapshot, "extends" would resolve cleanly and
      // no diagnostic would be produced at all.
      assert.ok(
        response.coverage.diagnostics?.some((d) => d.code === "ts_config_diagnostic" && d.message.includes("Cannot read file")),
        JSON.stringify(response.coverage),
      );
    } finally {
      rmSync(realDir, { recursive: true, force: true });
    }
  });
});

describe("limits", () => {
  test("a large synthetic snapshot still produces a single valid response", async () => {
    const fileCount = 150;
    const files: WireFile[] = [
      file("tsconfig.json", JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10" } })),
    ];
    for (let i = 0; i < fileCount; i++) {
      const isLast = i === fileCount - 1;
      const body = isLast
        ? `export const v${i} = ${i};\n`
        : `export { v${i + 1} } from "./m${i + 1}";\nexport const v${i} = ${i};\n`;
      files.push(file(`src/m${i}.ts`, body));
    }
    const started = Date.now();
    const { response, exitCode } = await runSidecar({ files });
    const elapsedMs = Date.now() - started;

    assert.equal(exitCode, 0);
    assert.equal(response.error, undefined);
    assert.equal(response.coverage.complete, true, JSON.stringify(response.coverage));
    assert.equal(response.import_edges?.length, fileCount - 1, `expected ${fileCount - 1} re-export edges`);
    // Not a hard product guarantee -- just proves this snapshot size does not
    // pathologically blow up. "Bounded" for this design means timeout_ms
    // self-enforcement, not a hardcoded file-count cap.
    assert.ok(elapsedMs < 20000, `analysis took ${elapsedMs}ms, expected well under 20s for ${fileCount} trivial files`);
  });

  function twoDelayableProjectFiles(): WireFile[] {
    return [
      file("proj1/tsconfig.json", JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10" } })),
      file("proj1/src/a.ts", `import { b } from "./b";\nconsole.log(b);\n`),
      file("proj1/src/b.ts", `export const b = 1;\n`),
      file("proj2/tsconfig.json", JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10" } })),
      file("proj2/src/a.ts", `import { b } from "./b";\nconsole.log(b);\n`),
      file("proj2/src/b.ts", `export const b = 1;\n`),
    ];
  }

  test("a small timeout_ms stops analysis early, reporting the deadline that was in effect", async () => {
    const delayed = await runSidecar(
      { files: twoDelayableProjectFiles(), timeout_ms: 5 },
      { COACH_TS_SIDECAR_TEST_DELAY_MS: "200" },
    );
    assert.equal(delayed.exitCode, 0);
    assert.equal(delayed.response.coverage.complete, false, JSON.stringify(delayed.response.coverage));
    assert.ok(
      delayed.response.coverage.diagnostics?.some((d) => d.code === "ts_sidecar_timeout"),
      JSON.stringify(delayed.response.coverage),
    );
    assert.ok(
      (delayed.response.coverage.counts?.projects_analyzed ?? 0) < 2,
      JSON.stringify(delayed.response.coverage),
    );
    assert.equal(
      delayed.response.coverage.budgets?.timeout_ms,
      5,
      `the deadline must be reported regardless of which of the two timeout-enforcement checks (pre-analysis vs. mid-loop) tripped -- this run trips the mid-loop one: ${JSON.stringify(delayed.response.coverage)}`,
    );
  });

  test("timeout_ms: 0 means no enforcement", async () => {
    const unbounded = await runSidecar(
      { files: twoDelayableProjectFiles(), timeout_ms: 0 },
      { COACH_TS_SIDECAR_TEST_DELAY_MS: "200" },
    );
    assert.equal(unbounded.exitCode, 0);
    assert.equal(unbounded.response.coverage.complete, true, JSON.stringify(unbounded.response.coverage));
    assert.equal(unbounded.response.coverage.counts?.projects_analyzed, 2, JSON.stringify(unbounded.response.coverage));
  });

  test("an unparseable tsconfig.json degrades to a diagnostic, not a crash", async () => {
    const { response, exitCode } = await runSidecar({
      files: [
        file("tsconfig.json", "{ this is not valid json !!! "),
        file("src/a.ts", `export const a = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0);
    assert.equal(response.error, undefined, JSON.stringify(response));
    assert.ok(
      response.coverage.diagnostics?.some((d) => d.code === "ts_config_diagnostic"),
      JSON.stringify(response.coverage),
    );
    assert.equal(response.coverage.complete, false, JSON.stringify(response.coverage));
  });
});

/**
 * A `@prisma/client` package mirrored into the snapshot's node_modules
 * (see vfs.ts's package-mirroring), so PrismaClient has real module
 * provenance -- REACHABILITY_SINK_CLASSES only matches a class declared
 * under this module specifier, not any in-snapshot class sharing the name
 * (see the "sink matching requires module provenance" spec below).
 */
function prismaPackageFiles(): WireFile[] {
  return [
    file("vendor/prisma-client/package.json", JSON.stringify({ name: "@prisma/client", main: "index" })),
    file(
      "vendor/prisma-client/index.ts",
      [
        `export class PrismaClient {`,
        `  user = {`,
        `    findMany(): Promise<unknown[]> {`,
        `      return Promise.resolve([]);`,
        `    },`,
        `    delete(): void {},`,
        `  };`,
        `}`,
        ``,
      ].join("\n"),
    ),
  ];
}

function reachabilityTsconfig(): WireFile {
  return file("tsconfig.json", JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10" } }));
}

describe("TS reachability", () => {
  test("resolved route-to-query facts and explicit coverage gaps", async () => {
    const { response, exitCode } = await runSidecar({
      files: [
        reachabilityTsconfig(),
        ...prismaPackageFiles(),
        file(
          "src/db.ts",
          [`import { PrismaClient } from "@prisma/client";`, `export const prisma = new PrismaClient();`, ``].join("\n"),
        ),
        file("src/helpers.ts", `export function helperFn(): void {}\n`),
        file(
          "src/dynamic-handler.ts",
          `export function handler(req: unknown, res: unknown): void {\n  console.log(req, res);\n}\n`,
        ),
        file(
          "src/app.ts",
          [
            `import { prisma } from "./db";`,
            `import { type helperFn } from "./helpers";`,
            `import unknownThing from "unresolved-external-package";`,
            ``,
            `interface App {`,
            `  get(path: string, handler: (req: unknown, res: unknown) => void): void;`,
            `}`,
            `declare const app: App;`,
            ``,
            `export async function getUsers(req: unknown, res: unknown): Promise<void> {`,
            `  const users = await prisma.user.findMany();`,
            `  console.log(users, req, res);`,
            `}`,
            `app.get("/users", getUsers);`,
            ``,
            `export function callsTypeOnly(req: unknown, res: unknown): void {`,
            `  helperFn();`,
            `  console.log(req, res);`,
            `}`,
            `app.get("/type-only", callsTypeOnly);`,
            ``,
            `export function callsUnresolvedExternal(req: unknown, res: unknown): void {`,
            `  unknownThing.doSomething();`,
            `  console.log(req, res);`,
            `}`,
            `app.get("/external", callsUnresolvedExternal);`,
            ``,
            `async function registerDynamicRoute(): Promise<void> {`,
            `  app.get("/dynamic", (await import("./dynamic-handler")).handler);`,
            `}`,
            `void registerDynamicRoute();`,
            ``,
          ].join("\n"),
        ),
      ],
    });

    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined, JSON.stringify(response));

    const facts = response.reachability_facts ?? [];
    const resolved = facts.filter((f) => f.source.endsWith("#getUsers"));
    assert.equal(resolved.length, 1, JSON.stringify(response.reachability_facts));
    assert.equal(resolved[0]?.sink, "(PrismaClient).findMany", JSON.stringify(resolved[0]));
    assert.equal(
      resolved[0]?.confidence,
      "resolved_direct",
      `getUsers -> prisma.user.findMany() must be a fully resolved fact, not an active Signal: ${JSON.stringify(resolved[0])}`,
    );
    assert.equal(resolved[0]?.kind, "possible_call_reachability", JSON.stringify(resolved[0]));
    assert.ok(resolved[0]?.algorithm_version, JSON.stringify(resolved[0]));
    assert.ok((resolved[0]?.path.length ?? 0) >= 2, JSON.stringify(resolved[0]));
    assert.equal(
      resolved[0]?.backend,
      "ts_project_sidecar",
      `backend must carry this sidecar's own provenance, distinguishing the fact from a Go-side one: ${JSON.stringify(resolved[0])}`,
    );

    assert.equal(
      facts.some((f) => f.source.endsWith("#callsTypeOnly")),
      false,
      `a type-only handler must produce no fabricated fact, only the gap diagnostic asserted below: ${JSON.stringify(facts)}`,
    );
    assert.equal(
      facts.some((f) => f.source.endsWith("#callsUnresolvedExternal")),
      false,
      `an unresolved-external-type handler must produce no fabricated fact, only the gap diagnostic asserted below: ${JSON.stringify(facts)}`,
    );
    assert.equal(
      facts.some((f) => f.source.includes("dynamic")),
      false,
      `a dynamic-import handler must produce no fabricated fact, only the gap diagnostic asserted below: ${JSON.stringify(facts)}`,
    );

    const diagCodes = new Set((response.coverage.diagnostics ?? []).map((d) => d.code));
    assert.ok(diagCodes.has("ts_reachability_type_only_gap"), JSON.stringify(response.coverage));
    assert.ok(diagCodes.has("ts_reachability_unresolved_type_gap"), JSON.stringify(response.coverage));
    assert.ok(diagCodes.has("ts_reachability_dynamic_import_gap"), JSON.stringify(response.coverage));

    // A ts_reachability_*_gap diagnostic must not flip this project-wide
    // Complete bit: reachability's own incompleteness is a Go-side concern
    // (pkg/projectmodel/ts_reachability.go's tsReachabilityGapDiagnosticCodes),
    // not a signal that this project's import/config analysis itself failed.
    assert.equal(response.coverage.complete, true, JSON.stringify(response.coverage));

    const callGraph = response.call_graph ?? [];
    assert.ok(
      callGraph.some((e) => e.from.endsWith("#getUsers") && e.to === "(PrismaClient).findMany"),
      JSON.stringify(callGraph),
    );
  });

  test("a bad tsconfig skips reachability facts rather than fabricating them", async () => {
    const badConfig = await runSidecar({
      files: [file("tsconfig.json", "{ this is not valid json !!! "), file("src/a.ts", `export const a = 1;\n`)],
    });
    assert.equal(badConfig.exitCode, 0);
    assert.equal(badConfig.response.coverage.complete, false, JSON.stringify(badConfig.response.coverage));
    assert.ok(
      badConfig.response.coverage.diagnostics?.some((d) => d.code === "ts_config_diagnostic"),
      JSON.stringify(badConfig.response.coverage),
    );
    assert.equal(badConfig.response.call_graph, undefined, JSON.stringify(badConfig.response));
    assert.equal(badConfig.response.reachability_facts, undefined, JSON.stringify(badConfig.response));
  });

  test("a handler imported from another file still resolves as a source", async () => {
    const { response, exitCode } = await runSidecar({
      files: [
        reachabilityTsconfig(),
        ...prismaPackageFiles(),
        file(
          "src/db.ts",
          [`import { PrismaClient } from "@prisma/client";`, `export const prisma = new PrismaClient();`, ``].join("\n"),
        ),
        file(
          "src/handlers.ts",
          [
            `import { prisma } from "./db";`,
            `export async function h(req: unknown, res: unknown): Promise<void> {`,
            `  await prisma.user.findMany();`,
            `  console.log(req, res);`,
            `}`,
          ].join("\n"),
        ),
        file(
          "src/app.ts",
          [
            `import { h } from "./handlers";`,
            `interface App {`,
            `  get(path: string, handler: (req: unknown, res: unknown) => void): void;`,
            `}`,
            `declare const app: App;`,
            `app.get("/a", h);`,
            ``,
          ].join("\n"),
        ),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined, JSON.stringify(response));

    const facts = response.reachability_facts ?? [];
    assert.equal(facts.length, 1, JSON.stringify(response));
    assert.equal(facts[0]?.source, "file:src/handlers.ts#h", JSON.stringify(facts));
    assert.equal(facts[0]?.sink, "(PrismaClient).findMany", JSON.stringify(facts));
  });

  const inlineHandlerApp = (registrations: string[]): WireFile[] => [
    reachabilityTsconfig(),
    ...prismaPackageFiles(),
    file(
      "src/db.ts",
      [`import { PrismaClient } from "@prisma/client";`, `export const prisma = new PrismaClient();`, ``].join("\n"),
    ),
    file(
      "src/app.ts",
      [
        `import { prisma } from "./db";`,
        `interface Handler {`,
        `  (req: unknown, res: unknown): void | Promise<void>;`,
        `}`,
        `interface App {`,
        `  get(path: string, handler: Handler): void;`,
        `  post(path: string, handler: Handler): void;`,
        `}`,
        `declare const app: App;`,
        `declare const controller: { list: Handler };`,
        `function loadUsers(): Promise<unknown[]> {`,
        `  return prisma.user.findMany();`,
        `}`,
        ...registrations,
        ``,
      ].join("\n"),
    ),
  ];

  test("an inline arrow handler is searched like a named one, under a source id naming its registration", async () => {
    const { response, exitCode } = await runSidecar({
      files: inlineHandlerApp([
        `app.get("/a", async (req, res) => {`,
        `  await prisma.user.findMany();`,
        `  console.log(req, res);`,
        `});`,
      ]),
    });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined, JSON.stringify(response));

    const facts = response.reachability_facts ?? [];
    assert.equal(facts.length, 1, JSON.stringify(response));
    assert.equal(facts[0]?.source, "file:src/app.ts#get /a", JSON.stringify(facts));
    assert.equal(facts[0]?.sink, "(PrismaClient).findMany", JSON.stringify(facts));
    assert.ok(
      !response.coverage.diagnostics?.some((d) => d.code === "ts_reachability_unresolved_handler_gap"),
      JSON.stringify(response.coverage),
    );
  });

  test("an inline function expression handler is searched, and an expression-bodied arrow is searched too", async () => {
    const { response, exitCode } = await runSidecar({
      files: inlineHandlerApp([
        `app.post("/a", function (req, res) {`,
        `  void prisma.user.findMany();`,
        `  console.log(req, res);`,
        `});`,
        `app.get("/b", () => prisma.user.findMany().then(() => undefined));`,
      ]),
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    const sources = (response.reachability_facts ?? []).map((f) => f.source).sort();
    assert.deepEqual(sources, ["file:src/app.ts#get /b", "file:src/app.ts#post /a"], JSON.stringify(response.reachability_facts));
  });

  test("a named function expression is identified by its registration, so it cannot collide with a declaration of the same name", async () => {
    const { response, exitCode } = await runSidecar({
      files: inlineHandlerApp([
        `function list(req: unknown, res: unknown): void {`,
        `  console.log(req, res);`,
        `}`,
        `app.get("/a", function list(req, res) {`,
        `  void prisma.user.findMany();`,
        `  console.log(req, res);`,
        `});`,
        `app.get("/b", list);`,
      ]),
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    const sources = (response.reachability_facts ?? []).map((f) => f.source);
    assert.deepEqual(sources, ["file:src/app.ts#get /a"], JSON.stringify(response.reachability_facts));
  });

  test("an inline handler's id names no line, so lines added above it, or inside its registration, leave it unchanged", async () => {
    const { response, exitCode } = await runSidecar({
      files: inlineHandlerApp([
        `// a comment above the registration`,
        `app.get(`,
        `  "/a",`,
        ``,
        `  (req, res) => {`,
        `    void prisma.user.findMany();`,
        `    console.log(req, res);`,
        `  },`,
        `);`,
      ]),
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    const sources = (response.reachability_facts ?? []).map((f) => f.source);
    assert.deepEqual(sources, ["file:src/app.ts#get /a"], JSON.stringify(response.reachability_facts));
  });

  test("two inline handlers registered for the same route in one file are both searched", async () => {
    const { response, exitCode } = await runSidecar({
      files: inlineHandlerApp([
        `app.get("/a", (req, res) => {`,
        `  void prisma.user.findMany();`,
        `  console.log(req, res);`,
        `});`,
        `app.get("/a", (req, res) => {`,
        `  void prisma.user.findMany();`,
        `  console.log(req, res);`,
        `});`,
      ]),
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    const sources = (response.reachability_facts ?? []).map((f) => f.source).sort();
    assert.deepEqual(sources, ["file:src/app.ts#get /a", "file:src/app.ts#get /a (2)"], JSON.stringify(response.reachability_facts));
  });

  test("the same inline route registered in two files is the first of its kind in each", async () => {
    const { response, exitCode } = await runSidecar({
      files: [
        ...inlineHandlerApp([`app.get("/a", () => prisma.user.findMany().then(() => undefined));`]),
        file(
          "src/other.ts",
          [
            `import { prisma } from "./db";`,
            `interface App {`,
            `  get(path: string, handler: () => unknown): void;`,
            `}`,
            `declare const app: App;`,
            `app.get("/a", () => prisma.user.findMany().then(() => undefined));`,
            ``,
          ].join("\n"),
        ),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    const sources = (response.reachability_facts ?? []).map((f) => f.source).sort();
    assert.deepEqual(sources, ["file:src/app.ts#get /a", "file:src/other.ts#get /a"], JSON.stringify(response.reachability_facts));
  });

  test("an inline handler inserted above another for the same route renumbers the one below it", async () => {
    const original = [`app.get("/a", () => prisma.user.findMany().then(() => undefined));`];
    const inserted = [`app.get("/a", () => undefined);`, ...original];
    const sources = async (registrations: string[]) => {
      const { response, exitCode } = await runSidecar({ files: inlineHandlerApp(registrations) });
      assert.equal(exitCode, 0, JSON.stringify(response));
      return (response.reachability_facts ?? []).map((f) => f.source);
    };

    assert.deepEqual(await sources(original), ["file:src/app.ts#get /a"]);
    assert.deepEqual(await sources(inserted), ["file:src/app.ts#get /a (2)"]);
  });

  test("the receiver is not part of an inline handler's id, so two receivers registering one route share a counter", async () => {
    const { response, exitCode } = await runSidecar({
      files: inlineHandlerApp([
        `declare const admin: App;`,
        `app.get("/a", () => prisma.user.findMany().then(() => undefined));`,
        `admin.get("/a", () => prisma.user.findMany().then(() => undefined));`,
      ]),
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    const sources = (response.reachability_facts ?? []).map((f) => f.source).sort();
    assert.deepEqual(sources, ["file:src/app.ts#get /a", "file:src/app.ts#get /a (2)"], JSON.stringify(response.reachability_facts));
  });

  test("a handler bound to a variable, or returned by a call, is an unresolved handler, not an inline one", async () => {
    const { response, exitCode } = await runSidecar({
      files: inlineHandlerApp([
        `const bound: Handler = async (req, res) => {`,
        `  await prisma.user.findMany();`,
        `  console.log(req, res);`,
        `};`,
        `declare function wrap(handler: Handler): Handler;`,
        `app.get("/a", bound);`,
        `app.get("/b", wrap(async (req, res) => {`,
        `  await prisma.user.findMany();`,
        `  console.log(req, res);`,
        `}));`,
      ]),
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(response.reachability_facts, undefined, JSON.stringify(response.reachability_facts));
    const gaps = (response.coverage.diagnostics ?? []).filter((d) => d.code === "ts_reachability_unresolved_handler_gap");
    assert.equal(gaps.length, 2, JSON.stringify(response.coverage));
  });

  test("an inline handler that calls a local helper is bounded like a named handler, not an unresolved handler", async () => {
    const { response, exitCode } = await runSidecar({
      files: inlineHandlerApp([
        `app.get("/a", async (req, res) => {`,
        `  await loadUsers();`,
        `  console.log(req, res);`,
        `});`,
      ]),
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(response.reachability_facts, undefined, JSON.stringify(response.reachability_facts));
    const codes = (response.coverage.diagnostics ?? []).map((d) => d.code);
    assert.ok(codes.includes("ts_reachability_local_call_not_followed_gap"), JSON.stringify(response.coverage));
    assert.ok(!codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(response.coverage));
  });

  test("a handler that is neither inline nor a named function (a member access) is an explicit gap, not silence", async () => {
    const { response, exitCode } = await runSidecar({
      files: inlineHandlerApp([`app.get("/a", controller.list);`]),
    });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined, JSON.stringify(response));

    assert.equal(response.reachability_facts, undefined, JSON.stringify(response.reachability_facts));
    assert.ok(
      response.coverage.diagnostics?.some((d) => d.code === "ts_reachability_unresolved_handler_gap"),
      JSON.stringify(response.coverage),
    );
    // A routine reachability gap does not flip the project-wide Complete bit
    // -- see the "resolved route-to-query facts" test above for why.
    assert.equal(response.coverage.complete, true, JSON.stringify(response.coverage));
  });

  const middlewareRouteApp = (registrations: string[]): WireFile[] => [
    reachabilityTsconfig(),
    ...prismaPackageFiles(),
    file(
      "src/db.ts",
      [`import { PrismaClient } from "@prisma/client";`, `export const prisma = new PrismaClient();`, ``].join("\n"),
    ),
    file(
      "src/app.ts",
      [
        `import { prisma } from "./db";`,
        `interface Handler {`,
        `  (req: unknown, res: unknown, next: () => void): void | Promise<void>;`,
        `}`,
        `interface Route {`,
        `  get(...handlers: Array<Handler | Handler[]>): Route;`,
        `  post(...handlers: Array<Handler | Handler[]>): Route;`,
        `  derive(): Route;`,
        `}`,
        `interface App {`,
        `  get(path: string, ...handlers: Array<Handler | Handler[]>): void;`,
        `  use(path: string, ...handlers: Array<Handler | Handler[]>): void;`,
        `  route(path: string): Route;`,
        `}`,
        `declare const app: App;`,
        `declare const somePath: string;`,
        `declare const settings: { get(name: string): string };`,
        `declare function authenticate(): Handler;`,
        `function auth(req: unknown, res: unknown, next: () => void): void {`,
        `  console.log(req, res);`,
        `  next();`,
        `}`,
        `async function listUsers(req: unknown, res: unknown): Promise<void> {`,
        `  await prisma.user.findMany();`,
        `  console.log(req, res);`,
        `}`,
        ...registrations,
        ``,
      ].join("\n"),
    ),
  ];
  const middlewareScan = async (registrations: string[]) => {
    const { response, exitCode } = await runSidecar({ files: middlewareRouteApp(registrations) });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined, JSON.stringify(response));
    return {
      sources: (response.reachability_facts ?? []).map((f) => f.source).sort(),
      codes: (response.coverage.diagnostics ?? []).map((d) => d.code),
      response,
    };
  };

  const expressApp = (registrations: string[], extra: WireFile[] = [], dependencies: string[] = ["express", "cors", "helmet"]): WireFile[] => [
    file("package.json", JSON.stringify({ dependencies: Object.fromEntries(dependencies.map((name) => [name, "*"])) })),
    reachabilityTsconfig(),
    ...prismaPackageFiles(),
    file("vendor/express/package.json", JSON.stringify({ name: "express", types: "index.d.ts" })),
    file(
      "vendor/express/index.d.ts",
      [
        `export = express;`,
        `declare function express(): express.Express;`,
        `declare namespace express {`,
        `  interface Handler { (req: unknown, res: unknown, next: () => void): void | Promise<void>; }`,
        `  interface IRoute { get(...handlers: Array<Handler | Handler[]>): IRoute; }`,
        `  interface Router {`,
        `    get(path: unknown, ...handlers: Array<Handler | Handler[]>): this;`,
        `    use(...args: unknown[]): this;`,
        `    route(path: unknown): IRoute;`,
        `  }`,
        `  interface Express extends Router {}`,
        `  function json(): Handler;`,
        `  function Router(): Router;`,
        `}`,
        ``,
      ].join("\n"),
    ),
    file("src/db.ts", [`import { PrismaClient } from "@prisma/client";`, `export const prisma = new PrismaClient();`, ``].join("\n")),
    ...extra,
    file(
      "src/app.ts",
      [
        `import express from "express";`,
        `import { prisma } from "./db";`,
        `const app = express();`,
        `const USERS = "/users";`,
        `declare const fastify: { get(path: string, ...rest: unknown[]): void; route(options: unknown): void };`,
        `declare function authenticate(): express.Handler;`,
        `declare function require(name: string): any;`,
        `async function listUsers(req: unknown, res: unknown): Promise<void> {`,
        `  await prisma.user.findMany();`,
        `  console.log(req, res);`,
        `}`,
        ...registrations,
        ``,
      ].join("\n"),
    ),
  ];
  const expressScan = async (registrations: string[], extra: WireFile[] = [], dependencies?: string[]) => {
    const { response, exitCode } = await runSidecar({ files: expressApp(registrations, extra, dependencies) });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined, JSON.stringify(response));
    return {
      sources: (response.reachability_facts ?? []).map((f) => f.source).sort(),
      codes: (response.coverage.diagnostics ?? []).map((d) => d.code),
      response,
    };
  };
  const tsconfigWithInterop = () => file("tsconfig.json", JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10", esModuleInterop: true } }));

  test("a route on an Express receiver is searched whatever its path expression, named by the path as written", async () => {
    const { sources, response } = await expressScan(
      [
        `app.get(USERS, listUsers);`,
        `app.get(\`/v\${USERS}\`, async (req, res) => {`,
        `  await prisma.user.findMany();`,
        `  console.log(req, res);`,
        `});`,
        `app.route(\`/c\${USERS}\`).get(async (req, res) => {`,
        `  await prisma.user.findMany();`,
        `  console.log(req, res);`,
        `});`,
      ],
      [tsconfigWithInterop()],
    );
    assert.deepEqual(sources, ["file:src/app.ts#get `/c${USERS}`", "file:src/app.ts#get `/v${USERS}`", "file:src/app.ts#listUsers"], JSON.stringify(response));
  });

  test("app.use is searched by the kind of each argument", async () => {
    const searched = await expressScan([`app.use(USERS, listUsers);`, `app.use("/api", async (req, res, next) => {`, `  await prisma.user.findMany();`, `  next();`, `});`], [tsconfigWithInterop()]);
    assert.deepEqual(searched.sources, ["file:src/app.ts#listUsers", "file:src/app.ts#use /api"], JSON.stringify(searched.response));
    assert.ok(!searched.codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(searched.response.coverage));

    const silent = await expressScan([`app.use(express.json());`, `const api = express.Router();`, `app.use("/api", api);`], [tsconfigWithInterop()]);
    assert.deepEqual(silent.sources, [], JSON.stringify(silent.response));
    assert.ok(!silent.codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(silent.response.coverage));

    const gap = await expressScan([`app.use(authenticate());`], [tsconfigWithInterop()]);
    assert.ok(gap.codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(gap.response.coverage));
  });

  test("a use path that is a regular expression or an array is a path, not a handler", async () => {
    const { sources, codes, response } = await expressScan(
      [`app.use(/^\\/api/, listUsers);`, `app.use(["/a", "/b"], listUsers);`],
      [tsconfigWithInterop()],
    );
    assert.deepEqual(sources, ["file:src/app.ts#listUsers"], JSON.stringify(response));
    assert.ok(!codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(response.coverage));
  });

  test("an array of functions in first position is a list of handlers, each searched, and not a path list", async () => {
    const handlers = await expressScan(
      [
        `async function requireUser(req: unknown, res: unknown): Promise<void> {`,
        `  await prisma.user.findMany();`,
        `  console.log(req, res);`,
        `}`,
        `app.use([requireUser, authenticate()]);`,
      ],
      [tsconfigWithInterop()],
    );
    assert.deepEqual(handlers.sources, ["file:src/app.ts#requireUser"], JSON.stringify(handlers.response));
    assert.ok(handlers.codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(handlers.response.coverage));

    const named = await expressScan([`app.use([listUsers]);`], [tsconfigWithInterop()]);
    assert.deepEqual(named.sources, ["file:src/app.ts#listUsers"], JSON.stringify(named.response));
    assert.ok(!named.codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(named.response.coverage));
  });

  test("an array that mixes a path and a function is a handler list, so the path in it is a gap", async () => {
    const { sources, codes, response } = await expressScan([`app.use(["/a", listUsers]);`], [tsconfigWithInterop()]);
    assert.deepEqual(sources, ["file:src/app.ts#listUsers"], JSON.stringify(response));
    assert.ok(codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(response.coverage));
  });

  test("an array of string-typed values and regular expressions is still a path list", async () => {
    const { sources, codes, response } = await expressScan([`app.use([USERS, /^\\/b/, "/c"], listUsers);`], [tsconfigWithInterop()]);
    assert.deepEqual(sources, ["file:src/app.ts#listUsers"], JSON.stringify(response));
    assert.ok(!codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(response.coverage));
  });

  test("an inline handler of a use without a path is named `use`, and a path written over several lines is named on one", async () => {
    const { sources, response } = await expressScan(
      [
        `app.use(async (req, res, next) => {`,
        `  await prisma.user.findMany();`,
        `  next();`,
        `});`,
        `app.get(USERS +`,
        `    "/x", async (req, res) => {`,
        `  await prisma.user.findMany();`,
        `  console.log(req, res);`,
        `});`,
      ],
      [tsconfigWithInterop()],
    );
    assert.deepEqual(sources, ['file:src/app.ts#get USERS + "/x"', "file:src/app.ts#use"], JSON.stringify(response));
  });

  test("a variable typed with an Express handler type is an unresolved handler, not a router mounted on a path", async () => {
    const { sources, codes, response } = await expressScan(
      [
        `const h: express.Handler = async (req, res) => {`,
        `  await prisma.user.findMany();`,
        `  console.log(req, res);`,
        `};`,
        `app.use(h);`,
        `app.get("/u", h);`,
      ],
      [tsconfigWithInterop()],
    );
    assert.deepEqual(sources, [], JSON.stringify(response));
    assert.equal(codes.filter((code) => code === "ts_reachability_unresolved_handler_gap").length, 2, JSON.stringify(response.coverage));
  });

  test("a call imported from a package that the snapshot does not hold is skipped, and a require of a path is first-party code", async () => {
    const external = await expressScan([`import cors from "cors";`, `app.use(cors());`], [tsconfigWithInterop()]);
    assert.ok(!external.codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(external.response.coverage));

    const firstParty = await expressScan(
      [`const relative = require("./x");`, `const absolute = require("/abs/x");`, `app.use(relative());`, `app.use(absolute());`],
      [tsconfigWithInterop()],
    );
    assert.equal(
      firstParty.codes.filter((code) => code === "ts_reachability_unresolved_handler_gap").length,
      2,
      JSON.stringify(firstParty.response.coverage),
    );
  });

  test("a call to a package is silent only when the package is a dependency of the project or a Node built-in", async () => {
    const listed = await expressScan([`import cors from "cors";`, `import helmet from "helmet";`, `app.use(cors());`, `app.use(helmet());`], [tsconfigWithInterop()]);
    assert.ok(!listed.codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(listed.response.coverage));

    const builtin = await expressScan([`import { createHash } from "node:crypto";`, `app.use(createHash("sha1"));`], [tsconfigWithInterop()], []);
    assert.ok(!builtin.codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(builtin.response.coverage));

    const bare = await expressScan([`import { randomUUID } from "crypto";`, `app.use(randomUUID());`], [tsconfigWithInterop()], []);
    assert.ok(!bare.codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(bare.response.coverage));
  });

  test("a scoped package with a subpath, a peer or optional dependency, a built-in subpath and a parent's listing are all dependencies", async () => {
    const nested = [file("packages/web/package.json", JSON.stringify({ name: "web" })), file("packages/web/src/entry.ts", `export const entry = 1;\n`)];
    const { codes, response } = await expressScan(
      [
        `import mw from "@scope/pkg/middleware";`,
        `import peer from "peer-lib";`,
        `import optional from "optional-lib";`,
        `import { readFile } from "fs/promises";`,
        `app.use(mw());`,
        `app.use(peer());`,
        `app.use(optional());`,
        `app.use(readFile("x"));`,
      ],
      [tsconfigWithInterop(), file("src/package.json", JSON.stringify({ peerDependencies: { "peer-lib": "*" }, optionalDependencies: { "optional-lib": "*" }, dependencies: { "@scope/pkg": "*" } })), ...nested],
      ["express"],
    );
    assert.ok(!codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(response.coverage));
    const parent = await expressScan([`import cors from "cors";`, `app.use(cors());`], [tsconfigWithInterop(), file("src/package.json", JSON.stringify({ name: "src" }))], ["express", "cors"]);
    assert.ok(!parent.codes.includes("ts_reachability_unresolved_handler_gap"), `the root package.json lists cors for files below it: ${JSON.stringify(parent.response.coverage)}`);
  });

  test("an import that is no dependency of the project is first-party code that could not be followed, so it is a gap", async () => {
    const unlisted = await expressScan([`import cors from "cors";`, `app.use(cors());`], [tsconfigWithInterop()], ["express"]);
    assert.ok(unlisted.codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(unlisted.response.coverage));

    const alias = await expressScan([`import { auth2 } from "@app/auth";`, `app.use(auth2());`], [tsconfigWithInterop()]);
    assert.ok(alias.codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(alias.response.coverage));

    const required = await expressScan([`const { guard } = require("@app/auth");`, `app.use(guard());`], [tsconfigWithInterop()]);
    assert.ok(required.codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(required.response.coverage));
  });

  test("a dependency that resolves to first-party source is searched or reported like a relative import, not skipped as a package", async () => {
    const workspace = [
      file("packages/auth/package.json", JSON.stringify({ name: "@app/auth", main: "index" })),
      file("packages/auth/index.ts", `export function guard(): (req: unknown, res: unknown) => void {\n  return () => undefined;\n}\n`),
    ];
    const { codes, response } = await expressScan([`import { guard } from "@app/auth";`, `app.use(guard());`], [tsconfigWithInterop(), ...workspace], ["express", "@app/auth"]);
    assert.ok(codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(response.coverage));
  });

  test("a package that only the package.json of another directory lists is no dependency of the file", async () => {
    const nested = [file("packages/web/package.json", JSON.stringify({ dependencies: { cors: "*" } }))];
    const { codes, response } = await expressScan([`import cors from "cors";`, `app.use(cors());`], [tsconfigWithInterop(), ...nested], ["express"]);
    assert.ok(codes.includes("ts_reachability_unresolved_handler_gap"), `src/app.ts is not under packages/web: ${JSON.stringify(response.coverage)}`);
  });

  test("a shorthand handler property and an array of hook functions in an options object are searched", async () => {
    const { sources, response } = await expressScan([
      `function handler(req: unknown, reply: unknown): void {`,
      `  void prisma.user.findMany();`,
      `  console.log(req, reply);`,
      `}`,
      `fastify.route({ method: "GET", url: "/j", handler });`,
      `fastify.get("/g", { preHandler: [async (req, reply) => {`,
      `  await prisma.user.findMany();`,
      `  console.log(req, reply);`,
      `}] }, () => undefined);`,
    ]);
    assert.deepEqual(sources, ["file:src/app.ts#get /g", "file:src/app.ts#handler"], JSON.stringify(response));
  });

  test("middleware bound by require of a package is skipped, and use on an unknown receiver is not a registration", async () => {
    const required = await expressScan([`const cors = require("cors");`, `app.use(cors());`], [tsconfigWithInterop()]);
    assert.ok(!required.codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(required.response.coverage));

    const unknown = await middlewareScan([`declare const bus: { use(...handlers: unknown[]): void };`, `bus.use(authenticate());`]);
    assert.ok(!unknown.codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(unknown.response.coverage));
  });

  test("an options object is searched by its function-valued and hook properties, and its configuration is skipped", async () => {
    const searched = await expressScan([
      `fastify.get("/a", { schema: { response: {} }, config: { rate: 1 }, preHandler: async (req, reply) => {`,
      `  await prisma.user.findMany();`,
      `  console.log(req, reply);`,
      `} }, () => undefined);`,
      `fastify.route({ method: "GET", url: "/b", handler(req: unknown, reply: unknown) {`,
      `  void prisma.user.findMany();`,
      `  console.log(req, reply);`,
      `} });`,
    ]);
    assert.deepEqual(searched.sources, ["file:src/app.ts#get /a", "file:src/app.ts#route /b"], JSON.stringify(searched.response));
    assert.ok(!searched.codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(searched.response.coverage));

    const gap = await expressScan([`fastify.get("/a", { preHandler: authenticate() }, () => undefined);`]);
    assert.ok(gap.codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(gap.response.coverage));

    const skipped = await expressScan([`fastify.get("/a", { config: authenticate(), schema: authenticate() }, () => undefined);`]);
    assert.ok(!skipped.codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(skipped.response.coverage));
  });

  test("an inline middleware inserted ahead of a handler renumbers the handler on the same route", async () => {
    const before = await middlewareScan([`app.get("/a", async (req, res) => {`, `  await prisma.user.findMany();`, `  console.log(req, res);`, `});`]);
    assert.deepEqual(before.sources, ["file:src/app.ts#get /a"]);
    const after = await middlewareScan([`app.get("/a", (req, res, next) => next(), async (req, res) => {`, `  await prisma.user.findMany();`, `  console.log(req, res);`, `});`]);
    assert.deepEqual(after.sources, ["file:src/app.ts#get /a (2)"]);
  });

  test("a handler after a clean middleware is searched, inline or named", async () => {
    const inline = await middlewareScan([
      `app.get("/a", auth, async (req, res) => {`,
      `  await prisma.user.findMany();`,
      `  console.log(req, res);`,
      `});`,
    ]);
    assert.deepEqual(inline.sources, ["file:src/app.ts#get /a"], JSON.stringify(inline.response));

    const named = await middlewareScan([`app.get("/a", auth, listUsers);`]);
    assert.deepEqual(named.sources, ["file:src/app.ts#listUsers"], JSON.stringify(named.response));
    assert.ok(!named.codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(named.response.coverage));
  });

  test("a parenthesised handler is an unresolved handler, not an inline one", async () => {
    const { sources, codes, response } = await middlewareScan([
      `app.get("/a", (async (req, res) => {`,
      `  await prisma.user.findMany();`,
      `  console.log(req, res);`,
      `}));`,
    ]);
    assert.deepEqual(sources, [], JSON.stringify(response));
    assert.ok(codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(response.coverage));
  });

  test("a handler in an array of handlers is searched", async () => {
    const { sources, response } = await middlewareScan([`app.get("/a", [auth, listUsers]);`]);
    assert.deepEqual(sources, ["file:src/app.ts#listUsers"], JSON.stringify(response));
  });

  test("a call result or a spread among the handlers is a gap, and the handlers around it are still searched", async () => {
    const callResult = await middlewareScan([`app.get("/a", auth, authenticate(), listUsers);`]);
    assert.deepEqual(callResult.sources, ["file:src/app.ts#listUsers"], JSON.stringify(callResult.response));
    assert.ok(callResult.codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(callResult.response.coverage));

    const spread = await middlewareScan([`const rest: Handler[] = [listUsers];`, `app.get("/b", auth, ...rest);`]);
    assert.deepEqual(spread.sources, [], JSON.stringify(spread.response));
    assert.ok(spread.codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(spread.response.coverage));
  });

  test("handlers registered through app.route(path).verb(...) are searched, for every verb in the chain", async () => {
    const { sources, response } = await middlewareScan([
      `app.route("/a").get(auth, listUsers).post(async (req, res) => {`,
      `  await prisma.user.findMany();`,
      `  console.log(req, res);`,
      `});`,
    ]);
    assert.deepEqual(sources, ["file:src/app.ts#listUsers", "file:src/app.ts#post /a"], JSON.stringify(response));
  });

  test("a route whose path is not a string literal, a chain with a call that is not a verb, and a method that is not a verb are not registrations", async () => {
    const { sources, codes, response } = await middlewareScan([
      `app.get(somePath, listUsers);`,
      `app.route(somePath).get(listUsers);`,
      `app.route("/a").derive().get(listUsers);`,
      `app.use("/mounted", listUsers);`,
    ]);
    assert.deepEqual(sources, [], JSON.stringify(response));
    assert.ok(!codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(response.coverage));
  });

  test("a get that takes one argument, or that does not belong to a route() chain, is not a registration", async () => {
    const { sources, codes, response } = await middlewareScan([`settings.get("env");`, `void listUsers;`]);
    assert.deepEqual(sources, [], JSON.stringify(response));
    assert.ok(!codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(response.coverage));
  });

  test("a dynamic import() inside a handler body is a gap, not silence", async () => {
    const { response, exitCode } = await runSidecar({
      files: [
        reachabilityTsconfig(),
        ...prismaPackageFiles(),
        file(
          "src/db.ts",
          [`import { PrismaClient } from "@prisma/client";`, `export const prisma = new PrismaClient();`, ``].join("\n"),
        ),
        file(
          "src/mod.ts",
          [
            `import { prisma } from "./db";`,
            `export async function doThing(): Promise<void> {`,
            `  await prisma.user.findMany();`,
            `}`,
          ].join("\n"),
        ),
        file(
          "src/app.ts",
          [
            `interface App {`,
            `  get(path: string, handler: (req: unknown, res: unknown) => void): void;`,
            `}`,
            `declare const app: App;`,
            `export async function h(req: unknown, res: unknown): Promise<void> {`,
            `  const m = await import("./mod");`,
            `  m.doThing();`,
            `  console.log(req, res);`,
            `}`,
            `app.get("/a", h);`,
            ``,
          ].join("\n"),
        ),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined, JSON.stringify(response));

    assert.equal(response.reachability_facts, undefined, JSON.stringify(response.reachability_facts));
    assert.ok(
      response.coverage.diagnostics?.some((d) => d.code === "ts_reachability_dynamic_import_gap"),
      JSON.stringify(response.coverage),
    );
    // A routine reachability gap does not flip the project-wide Complete bit
    // -- see the "resolved route-to-query facts" test above for why.
    assert.equal(response.coverage.complete, true, JSON.stringify(response.coverage));
  });

  test("a call through a dynamic import() binding inside an inline handler body is a gap, like one inside a named handler", async () => {
    const { response, exitCode } = await runSidecar({
      files: [
        file("src/mod.ts", [`export async function doThing(): Promise<void> {}`, ``].join("\n")),
        ...inlineHandlerApp([
          `app.get("/a", async (req, res) => {`,
          `  const m = await import("./mod");`,
          `  await m.doThing();`,
          `  console.log(req, res);`,
          `});`,
        ]),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined, JSON.stringify(response));

    const codes = (response.coverage.diagnostics ?? []).map((d) => d.code);
    assert.ok(codes.includes("ts_reachability_dynamic_import_gap"), JSON.stringify(response.coverage));
    assert.ok(!codes.includes("ts_reachability_unresolved_handler_gap"), JSON.stringify(response.coverage));
  });

  test("calling the same sink twice from one source yields exactly one fact", async () => {
    const { response, exitCode } = await runSidecar({
      files: [
        reachabilityTsconfig(),
        ...prismaPackageFiles(),
        file(
          "src/db.ts",
          [`import { PrismaClient } from "@prisma/client";`, `export const prisma = new PrismaClient();`, ``].join("\n"),
        ),
        file(
          "src/app.ts",
          [
            `import { prisma } from "./db";`,
            `interface App {`,
            `  get(path: string, handler: (req: unknown, res: unknown) => void): void;`,
            `}`,
            `declare const app: App;`,
            `export async function h(req: unknown, res: unknown): Promise<void> {`,
            `  await prisma.user.findMany();`,
            `  await prisma.user.findMany();`,
            `  console.log(req, res);`,
            `}`,
            `app.get("/a", h);`,
            ``,
          ].join("\n"),
        ),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined, JSON.stringify(response));

    const facts = response.reachability_facts ?? [];
    assert.equal(facts.length, 1, JSON.stringify(facts));
    assert.equal(new Set(facts.map((f) => f.id)).size, facts.length, JSON.stringify(facts));

    const callGraph = response.call_graph ?? [];
    assert.equal(callGraph.length, 1, JSON.stringify(callGraph));
  });

  test("a handler registered from two tsconfig projects yields exactly one fact and one edge", async () => {
    const { response, exitCode } = await runSidecar({
      files: [
        ...prismaPackageFiles(),
        file(
          "shared/db.ts",
          [`import { PrismaClient } from "@prisma/client";`, `export const prisma = new PrismaClient();`, ``].join("\n"),
        ),
        file(
          "shared/handler.ts",
          [
            `import { prisma } from "./db";`,
            `export async function getUsers(req: unknown, res: unknown): Promise<void> {`,
            `  await prisma.user.findMany();`,
            `  console.log(req, res);`,
            `}`,
          ].join("\n"),
        ),
        file("proj1/tsconfig.json", JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10" } })),
        file(
          "proj1/reg.ts",
          [
            `import { getUsers } from "../shared/handler";`,
            `interface App {`,
            `  get(path: string, handler: (req: unknown, res: unknown) => void): void;`,
            `}`,
            `declare const app: App;`,
            `app.get("/users", getUsers);`,
            ``,
          ].join("\n"),
        ),
        file("proj2/tsconfig.json", JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10" } })),
        file(
          "proj2/reg.ts",
          [
            `import { getUsers } from "../shared/handler";`,
            `interface App {`,
            `  get(path: string, handler: (req: unknown, res: unknown) => void): void;`,
            `}`,
            `declare const app: App;`,
            `app.get("/users", getUsers);`,
            ``,
          ].join("\n"),
        ),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined, JSON.stringify(response));

    const facts = response.reachability_facts ?? [];
    assert.equal(facts.length, 1, `expected one function at one repo path walked once across the whole request, not once per project's own Program: ${JSON.stringify(facts)}`);
    assert.equal(facts[0]?.source, "file:shared/handler.ts#getUsers", JSON.stringify(facts));
    assert.equal(facts[0]?.sink, "(PrismaClient).findMany", JSON.stringify(facts));

    const callGraph = response.call_graph ?? [];
    assert.equal(callGraph.length, 1, JSON.stringify(callGraph));
  });

  test("an inline handler in a file two tsconfig projects list is searched once, under one id, not once per project", async () => {
    const projectConfig = JSON.stringify({
      compilerOptions: { module: "commonjs", moduleResolution: "node10" },
      include: ["../shared/**/*.ts"],
    });
    const { response, exitCode } = await runSidecar({
      files: [
        ...prismaPackageFiles(),
        file("proj1/tsconfig.json", projectConfig),
        file("proj2/tsconfig.json", projectConfig),
        file(
          "shared/routes.ts",
          [
            `import { PrismaClient } from "@prisma/client";`,
            `const prisma = new PrismaClient();`,
            `interface App {`,
            `  get(path: string, handler: (req: unknown, res: unknown) => void): void;`,
            `}`,
            `declare const app: App;`,
            `app.get("/users", async (req, res) => {`,
            `  await prisma.user.findMany();`,
            `  console.log(req, res);`,
            `});`,
            ``,
          ].join("\n"),
        ),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined, JSON.stringify(response));

    const facts = response.reachability_facts ?? [];
    assert.equal(facts.length, 1, `one inline function in one file is one source, however many projects list the file: ${JSON.stringify(facts)}`);
    assert.equal(facts[0]?.source, "file:shared/routes.ts#get /users", JSON.stringify(facts));
    assert.equal((response.call_graph ?? []).length, 1, JSON.stringify(response.call_graph));
  });

  test("sink matching requires module provenance, not just a matching class name", async () => {
    const { response, exitCode } = await runSidecar({
      files: [
        reachabilityTsconfig(),
        file(
          "src/domain.ts",
          [
            `export class PrismaClient {`,
            `  user = { delete(): void {} };`,
            `}`,
          ].join("\n"),
        ),
        file(
          "src/app.ts",
          [
            `import { PrismaClient } from "./domain";`,
            `const prisma = new PrismaClient();`,
            `interface App {`,
            `  get(path: string, handler: (req: unknown, res: unknown) => void): void;`,
            `}`,
            `declare const app: App;`,
            `export function h(req: unknown, res: unknown): void {`,
            `  prisma.user.delete();`,
            `  console.log(req, res);`,
            `}`,
            `app.get("/a", h);`,
            ``,
          ].join("\n"),
        ),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.error, undefined, JSON.stringify(response));

    const facts = response.reachability_facts ?? [];
    assert.equal(facts.some((f) => f.sink === "(PrismaClient).delete"), false, JSON.stringify(facts));
    const callGraph = response.call_graph ?? [];
    assert.equal(callGraph.some((e) => e.to === "(PrismaClient).delete"), false, JSON.stringify(callGraph));
    assert.ok(
      response.coverage.diagnostics?.some((d) => d.code === "ts_reachability_local_call_not_followed_gap"),
      `expected the call surfaced as an explicit truncation gap instead of silently dropped: ${JSON.stringify(response.coverage)}`,
    );
  });
});

describe("diagnostics", () => {
  test("diagnostic messages never leak the synthetic virtual-root path", async () => {
    // A root-scoped monorepo tsconfig whose "include" matches nothing in the
    // snapshot drives TS's own "No inputs were found" config diagnostic,
    // whose message text embeds the *absolute* path of the config file --
    // vfs.ts's internal VIRTUAL_ROOT synthetic prefix, not a repo-relative
    // one -- unless the sidecar strips it before putting the message on the
    // wire.
    const { response, exitCode } = await runSidecar({
      files: [
        file(
          "packages/api/tsconfig.json",
          JSON.stringify({
            compilerOptions: { module: "commonjs", moduleResolution: "node10" },
            include: ["src/**/*"],
          }),
        ),
      ],
    });
    assert.equal(exitCode, 0);
    assert.equal(response.error, undefined, JSON.stringify(response));
    const configDiagnostics = response.coverage.diagnostics?.filter((d) => d.code === "ts_config_diagnostic") ?? [];
    assert.ok(configDiagnostics.length > 0, JSON.stringify(response.coverage));
    for (const d of configDiagnostics) {
      assert.ok(!d.message.includes("/coach-snapshot"), `diagnostic message leaked the virtual root: ${d.message}`);
    }
    assert.ok(
      configDiagnostics.some((d) => d.path === "packages/api/tsconfig.json"),
      `expected the diagnostic's path field to stay repo-relative even though this test only checks message text: ${JSON.stringify(response.coverage)}`,
    );
  });
});

/**
 * Acceptance coverage for following tsconfig `references` (#628): a project that sets "files": [] and lists
 * `references` to the configs that own the sources, as create-vite generates for React, lists nothing itself. The
 * expectations are written by hand from the TypeScript handbook's rules for project references and from the chief's
 * design on #628, not from the sidecar's output:
 *   - a reference to a directory is that directory's tsconfig.json, and a reference to a file is that file;
 *   - the reference graph is walked once per config, a cycle gets a diagnostic and is not a failure;
 *   - references are not inherited through `extends`;
 *   - a file listed by two projects is analysed once, and the first config in sorted path order resolves its imports;
 *   - a reference that does not resolve, or points outside the repository, is a named diagnostic and makes the model
 *     incomplete; one inside the repository but outside the requested roots is named and not followed.
 */
function edgeTargetsFrom(response: WireResponse, from: string): string[] {
  return (response.import_edges ?? []).filter((edge) => edge.from === from).map((edge) => edge.to);
}

function codes(response: WireResponse): string[] {
  return (response.coverage.diagnostics ?? []).map((d) => d.code);
}

const bundler = { module: "esnext", moduleResolution: "bundler", target: "es2023", noEmit: true };

// The create-vite react-ts layout, with the comments and trailing commas its tsconfig files carry.
const solutionStyleRoot = `{
  "files": [],
  "references": [
    { "path": "./tsconfig.app.json" },
    { "path": "./tsconfig.node.json" }, // the Node side
  ]
}
`;
const appConfig = `{
  "compilerOptions": {
    /* Bundler mode */
    "module": "esnext",
    "moduleResolution": "bundler",
    "types": ["vite/client"],
    "jsx": "react-jsx",
    "noEmit": true,
  },
  "include": ["src"],
}
`;
const nodeConfig = `{
  "compilerOptions": { "module": "nodenext", "types": ["node"], "noEmit": true },
  "include": ["vite.config.ts"]
}
`;

describe("tsconfig references (#628)", () => {
  test("a solution-style root opens the configs it references, so their sources are listed and analysed", async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["."],
      files: [
        file("tsconfig.json", solutionStyleRoot),
        file("tsconfig.app.json", appConfig),
        file("tsconfig.node.json", nodeConfig),
        file("src/main.tsx", `import App from "./App";\nconsole.log(App);\n`),
        file("src/App.tsx", `export default function App() { return null; }\n`),
        file("vite.config.ts", `export default {};\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(response.coverage.complete, true, JSON.stringify(response.coverage));
    assert.equal(response.coverage.counts?.tsconfig_count, 3, "the root and the two configs it references are opened");
    assert.equal(response.coverage.counts?.files_analyzed, 3, JSON.stringify(response.coverage));
    assert.deepEqual(codes(response), [], "files: [] and a type package that is not in the snapshot raise no diagnostic");
    assert.deepEqual(edgeTargetsFrom(response, "file:src/main.tsx"), ["file:src/App.tsx"]);
    const root = rootScopes(response).find((scope) => scope.root === ".");
    assert.deepEqual(root?.analyzed_paths, ["src/App.tsx", "src/main.tsx", "vite.config.ts"], JSON.stringify(root));
    assert.equal(root?.unlisted_paths, undefined, JSON.stringify(root));
  });

  test("a reference to a directory is that directory's tsconfig.json, and a reference to a file is used as written", async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["."],
      files: [
        file("tsconfig.json", `{ "files": [], "references": [{ "path": "./packages/a" }, { "path": "./packages/b/tsconfig.lib.json" }] }`),
        file("packages/a/tsconfig.json", JSON.stringify({ compilerOptions: bundler, include: ["src"] })),
        file("packages/a/src/a.ts", `export const a = 1;\n`),
        file("packages/b/tsconfig.lib.json", JSON.stringify({ compilerOptions: bundler, include: ["src"] })),
        file("packages/b/src/b.ts", `export const b = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(response.coverage.complete, true, JSON.stringify(response.coverage));
    assert.equal(response.coverage.counts?.tsconfig_count, 3);
    assert.equal(response.coverage.counts?.files_analyzed, 2);
    assert.equal(rootScopes(response)[0]?.unlisted_paths, undefined, JSON.stringify(rootScopes(response)));
  });

  test("a reference cycle gets a diagnostic, each config is opened once, and the analysis still completes", async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["."],
      files: [
        file("a/tsconfig.json", JSON.stringify({ compilerOptions: bundler, include: ["src"], references: [{ path: "../b" }] })),
        file("a/src/a.ts", `export const a = 1;\n`),
        file("b/tsconfig.json", JSON.stringify({ compilerOptions: bundler, include: ["src"], references: [{ path: "../a" }] })),
        file("b/src/b.ts", `export const b = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(response.coverage.counts?.tsconfig_count, 2);
    assert.equal(response.coverage.counts?.files_analyzed, 2);
    assert.equal(response.coverage.complete, true, "a cycle skips no source");
    assert.deepEqual(codes(response), ["ts_reference_cycle"], JSON.stringify(response.coverage.diagnostics));
  });

  test("a config reached by two paths, one of them through a cycle, is reported as part of exactly one cycle", async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["."],
      files: [
        file("a/tsconfig.json", JSON.stringify({ compilerOptions: bundler, include: ["src"], references: [{ path: "../b" }, { path: "../c" }] })),
        file("a/src/a.ts", `export const a = 1;\n`),
        file("b/tsconfig.json", JSON.stringify({ compilerOptions: bundler, include: ["src"], references: [{ path: "../c" }] })),
        file("b/src/b.ts", `export const b = 1;\n`),
        file("c/tsconfig.json", JSON.stringify({ compilerOptions: bundler, include: ["src"], references: [{ path: "../b" }] })),
        file("c/src/c.ts", `export const c = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.deepEqual(codes(response), ["ts_reference_cycle"], "c is reached from a and from b; the b-c cycle is one cycle: " + JSON.stringify(response.coverage.diagnostics));
  });

  test("a reference with an empty path names no config and is not a cycle", async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["."],
      files: [
        file("tsconfig.json", JSON.stringify({ compilerOptions: bundler, include: ["src"], references: [{ path: "" }] })),
        file("src/a.ts", `export const a = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.ok(!codes(response).includes("ts_reference_cycle"), JSON.stringify(response.coverage.diagnostics));
    assert.equal(response.coverage.counts?.files_analyzed, 1);
  });

  test("a reference that does not resolve, inside the roots, is named and makes the model incomplete", async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["."],
      files: [
        file("tsconfig.json", JSON.stringify({ compilerOptions: bundler, include: ["src"], references: [{ path: "./missing" }] })),
        file("src/a.ts", `export const a = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(response.coverage.complete, false);
    const diagnostic = response.coverage.diagnostics?.find((d) => d.code === "ts_reference_unresolved");
    assert.ok(diagnostic, JSON.stringify(response.coverage.diagnostics));
    assert.equal(diagnostic.path, "tsconfig.json", "it names the config that holds the reference");
    assert.match(diagnostic.message, /missing\/tsconfig\.json/, "and the file it looked for");
  });

  test("a reference that points outside the repository is never followed, is named, and makes the model incomplete", async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["."],
      files: [
        file("tsconfig.json", JSON.stringify({ compilerOptions: bundler, include: ["src"], references: [{ path: "../../elsewhere" }] })),
        file("src/a.ts", `export const a = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(response.coverage.complete, false);
    assert.ok(codes(response).includes("ts_reference_outside_repository"), JSON.stringify(response.coverage.diagnostics));
    assert.equal(response.coverage.counts?.tsconfig_count, 1);
  });

  test("a reference inside the repository but outside the requested roots is named and not followed, and the root stays complete (row A)", async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["packages/app"],
      files: [
        file("packages/app/tsconfig.json", JSON.stringify({ compilerOptions: bundler, include: ["src"], references: [{ path: "../lib" }] })),
        file("packages/app/src/a.ts", `export const a = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(response.coverage.complete, true, JSON.stringify(response.coverage));
    const diagnostic = response.coverage.diagnostics?.find((d) => d.code === "ts_reference_outside_roots");
    assert.ok(diagnostic, JSON.stringify(response.coverage.diagnostics));
    assert.equal(diagnostic.path, "packages/app/tsconfig.json");
    assert.match(diagnostic.message, /packages\/lib\/tsconfig\.json/);
    assert.equal(response.coverage.counts?.files_seen, 2, "files_seen counts only packages/app: the tsconfig and the source");
    assert.equal(response.coverage.counts?.tsconfig_count, 1);
  });

  test("a solution-style app config whose reference lies outside the roots lists nothing, so its sources are unlisted (row B)", async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["packages/app"],
      files: [
        file("packages/app/tsconfig.json", `{ "files": [], "references": [{ "path": "../shared/tsconfig.app.json" }] }`),
        file("packages/app/src/a.ts", `export const a = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.ok(codes(response).includes("ts_reference_outside_roots"), JSON.stringify(response.coverage.diagnostics));
    const root = rootScopes(response).find((scope) => scope.root === "packages/app");
    assert.deepEqual(root?.unlisted_paths, ["packages/app/src/a.ts"], JSON.stringify(root));
  });

  test("a referenced config the request holds but the roots do not cover is named and not opened", async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["packages/app"],
      files: [
        file("packages/app/tsconfig.json", JSON.stringify({ compilerOptions: bundler, include: ["src"], references: [{ path: "../lib" }] })),
        file("packages/app/src/a.ts", `export const a = 1;\n`),
        file("packages/lib/tsconfig.json", JSON.stringify({ compilerOptions: bundler, include: ["src"] })),
        file("packages/lib/src/l.ts", `export const l = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.ok(codes(response).includes("ts_reference_outside_roots"), JSON.stringify(response.coverage.diagnostics));
    assert.equal(response.coverage.counts?.tsconfig_count, 1, "the lib config is outside the roots, so it is not opened");
  });

  test("diagnostics are reported in sorted path order, whatever order the references are written in", async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["."],
      files: [
        file("tsconfig.json", JSON.stringify({ files: [], references: [{ path: "z" }, { path: "a" }] })),
        file("z/tsconfig.json", JSON.stringify({ compilerOptions: bundler, references: [{ path: "../missing-z" }] })),
        file("a/tsconfig.json", JSON.stringify({ compilerOptions: bundler, references: [{ path: "../missing-a" }] })),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    const unresolved = (response.coverage.diagnostics ?? []).filter((d) => d.code === "ts_reference_unresolved").map((d) => d.path);
    assert.deepEqual(unresolved, ["a/tsconfig.json", "z/tsconfig.json"]);
  });

  test("references are not inherited through extends", async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["."],
      files: [
        file("base/tsconfig.base.json", JSON.stringify({ compilerOptions: bundler, references: [{ path: "../other" }] })),
        file("tsconfig.json", JSON.stringify({ extends: "./base/tsconfig.base.json", include: ["src"] })),
        file("src/a.ts", `export const a = 1;\n`),
        file("other/tsconfig.json", JSON.stringify({ compilerOptions: bundler, include: ["src"] })),
        file("other/src/o.ts", `export const o = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(response.coverage.counts?.tsconfig_count, 2, "the root and other/tsconfig.json (found under the root) are opened; base is not a project");
    assert.deepEqual(codes(response), [], JSON.stringify(response.coverage.diagnostics));
  });

  test("a file two projects list is analysed once, by the first config in sorted path order, and counted once in one aggregate, while a file only one project lists is not counted", async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["."],
      files: [
        file("tsconfig.json", `{ "files": [], "references": [{ "path": "./b" }, { "path": "./a" }] }`),
        file("a/tsconfig.json", JSON.stringify({ compilerOptions: { ...bundler, paths: { "@y": ["./y.ts"] } }, include: ["../shared", "own"] })),
        file("a/own/o.ts", `export const own = 1;\n`),
        file("a/y.ts", `export const fromA = 1;\n`),
        file("b/tsconfig.json", JSON.stringify({ compilerOptions: { ...bundler, paths: { "@y": ["./y.ts"] } }, include: ["../shared"] })),
        file("b/y.ts", `export const fromB = 1;\n`),
        file("shared/x.ts", `import { fromA } from "@y";\nconsole.log(fromA);\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(response.coverage.counts?.files_listed_by_multiple_projects, 1, JSON.stringify(response.coverage.counts));
    assert.deepEqual(edgeTargetsFrom(response, "file:shared/x.ts"), ["file:a/y.ts"], "a/tsconfig.json sorts before b/tsconfig.json");
    assert.equal(response.coverage.diagnostics?.filter((d) => d.path === "shared/x.ts").length ?? 0, 0, "one aggregate count, no per-file message");
  });
});

describe("cycleDiagnostics (#628)", () => {
  /** A graph that fails the test, instead of hanging it, once a walk looks configs up more often than visiting each once allows. */
  class BoundedGraph extends Map<string, string[]> {
    lookups = 0;
    constructor(private readonly limit: number) {
      super();
    }
    override get(key: string): string[] | undefined {
      if (++this.lookups > this.limit) throw new Error(`more than ${this.limit} lookups: a config is visited more than once`);
      return super.get(key);
    }
  }

  test("a deep diamond of references with no cycle gets no diagnostic, and visits each config once", () => {
    const layers = 40;
    const graph = new BoundedGraph(4 * layers);
    for (let layer = 0; layer < layers; layer++) {
      graph.set(`l${layer}x`, [`l${layer + 1}x`, `l${layer + 1}y`]);
      graph.set(`l${layer}y`, [`l${layer + 1}x`, `l${layer + 1}y`]);
    }
    graph.set(`l${layers}x`, []);
    graph.set(`l${layers}y`, []);

    assert.deepEqual(cycleDiagnostics(graph), []);
  });
});

describe("tsconfig extends cycles (#1096)", { concurrency: false }, () => {
  const withinTenSeconds = { timeout: 10_000 };
  const bundler = { moduleResolution: "bundler", module: "esnext", target: "es2022" };

  function cycleDiagnostics(response: WireResponse) {
    return (response.coverage.diagnostics ?? []).filter((d) => d.code === "ts_extends_cycle");
  }

  const cycleMessages = (response: WireResponse) => cycleDiagnostics(response).map((d) => d.message);

  test("a config that extends itself ends the chain, names the cycle, and leaves the scan incomplete", withinTenSeconds, async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["."],
      files: [
        file("tsconfig.json", JSON.stringify({ extends: "./tsconfig.json", compilerOptions: bundler, include: ["src"] })),
        file("src/a.ts", `export const a = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    const [diagnostic] = cycleDiagnostics(response);
    assert.ok(diagnostic, JSON.stringify(response.coverage.diagnostics));
    assert.match(diagnostic.message, /tsconfig\.json -> tsconfig\.json/);
    assert.equal(response.coverage.complete, false);
  });

  test("a chain that returns to its start names every config on the cycle", withinTenSeconds, async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["."],
      files: [
        file("tsconfig.json", JSON.stringify({ extends: "./tsconfig.a.json", compilerOptions: bundler, include: ["src"] })),
        file("tsconfig.a.json", JSON.stringify({ extends: "./tsconfig.json" })),
        file("src/a.ts", `export const a = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    const [diagnostic] = cycleDiagnostics(response);
    assert.ok(diagnostic, JSON.stringify(response.coverage.diagnostics));
    assert.match(diagnostic.message, /tsconfig\.json -> tsconfig\.a\.json -> tsconfig\.json/);
    assert.equal(response.coverage.complete, false);
  });

  test("a cycle reached only through a reference is stopped the same way", withinTenSeconds, async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["."],
      files: [
        file("tsconfig.json", JSON.stringify({ files: [], references: [{ path: "./tsconfig.app.json" }] })),
        file("tsconfig.app.json", JSON.stringify({ extends: "./tsconfig.base.json", include: ["src"] })),
        file("tsconfig.base.json", JSON.stringify({ extends: "./tsconfig.app.json", compilerOptions: bundler })),
        file("src/a.ts", `export const a = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 1, JSON.stringify(response.coverage.diagnostics));
    assert.equal(response.coverage.complete, false);
  });

  test("an extends array with a cycle in one base is stopped too", withinTenSeconds, async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["."],
      files: [
        file("tsconfig.json", JSON.stringify({ extends: ["./tsconfig.ok.json", "./tsconfig.loop.json"], include: ["src"] })),
        file("tsconfig.ok.json", JSON.stringify({ compilerOptions: bundler })),
        file("tsconfig.loop.json", JSON.stringify({ extends: "./tsconfig.loop.json" })),
        file("src/a.ts", `export const a = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 1, JSON.stringify(response.coverage.diagnostics));
  });

  test("a project that does not reach the cycle is still analysed", withinTenSeconds, async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["."],
      files: [
        file("a/tsconfig.json", JSON.stringify({ extends: "./tsconfig.json", include: ["src"] })),
        file("a/src/x.ts", `export const x = 1;\n`),
        file("b/tsconfig.json", JSON.stringify({ compilerOptions: bundler, include: ["src"] })),
        file("b/src/y.ts", `import { z } from "./z";\nexport const y = z;\n`),
        file("b/src/z.ts", `export const z = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 1);
    assert.deepEqual(edgeTargetsFrom(response, "file:b/src/y.ts"), ["file:b/src/z.ts"], "b does not reach the cycle, so it is opened");
  });

  test("an extends written without .json and with backslashes names the same file, so its cycle is found", withinTenSeconds, async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["."],
      files: [
        file("tsconfig.json", JSON.stringify({ extends: ".\\tsconfig.a", compilerOptions: bundler, include: ["src"] })),
        file("tsconfig.a.json", JSON.stringify({ extends: "./tsconfig" })),
        file("src/a.ts", `export const a = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 1, JSON.stringify(response.coverage.diagnostics));
  });

  const hangBudgetMs = 8_000;

  function scan(files: ReturnType<typeof file>[]) {
    return runSidecarWithin(hangBudgetMs, { roots: ["."], files });
  }

  test("an extends of \".\" names the config's own directory, so a config that extends it at the root is a cycle (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("tsconfig.json", JSON.stringify({ extends: ".", compilerOptions: bundler, include: ["src"] })),
      file("src/a.ts", `export const a = 1;\n`),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    const [diagnostic] = cycleDiagnostics(response);
    assert.ok(diagnostic, JSON.stringify(response.coverage.diagnostics));
    assert.match(diagnostic.message, /tsconfig\.json -> tsconfig\.json/);
    assert.equal(response.coverage.complete, false);
  });

  test("an extends of \".\" in a nested config is a cycle, and the sibling project is still analysed (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("a/tsconfig.json", JSON.stringify({ extends: ".", include: ["src"] })),
      file("a/src/x.ts", `export const x = 1;\n`),
      file("b/tsconfig.json", JSON.stringify({ compilerOptions: bundler, include: ["src"] })),
      file("b/src/y.ts", `import { z } from "./z";\nexport const y = z;\n`),
      file("b/src/z.ts", `export const z = 1;\n`),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.match(cycleDiagnostics(response)[0]?.message ?? "", /a\/tsconfig\.json -> a\/tsconfig\.json/);
    assert.deepEqual(edgeTargetsFrom(response, "file:b/src/y.ts"), ["file:b/src/z.ts"]);
  });

  test("an extends of \".\" names the tsconfig.json beside the config, so a loop through it is found (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("tsconfig.json", JSON.stringify({ extends: "./tsconfig.app.json", compilerOptions: bundler, include: ["src"] })),
      file("tsconfig.app.json", JSON.stringify({ extends: "." })),
      file("src/a.ts", `export const a = 1;\n`),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 1, JSON.stringify(response.coverage.diagnostics));
  });

  test("an extends of \".\" that reaches a plain tsconfig.json is not a cycle (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("tsconfig.json", JSON.stringify({ files: [], references: [{ path: "./pkg/tsconfig.app.json" }] })),
      file("pkg/tsconfig.json", JSON.stringify({ compilerOptions: bundler })),
      file("pkg/tsconfig.app.json", JSON.stringify({ extends: ".", include: ["src"] })),
      file("pkg/src/a.ts", `export const a = 1;\n`),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 0, JSON.stringify(response.coverage.diagnostics));
  });

  test("a config that extends a cyclic base is not opened either (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("tsconfig.json", JSON.stringify({ extends: "./tsconfig.mid.json", compilerOptions: bundler, include: ["src"] })),
      file("tsconfig.mid.json", JSON.stringify({ extends: "./tsconfig.loop.json" })),
      file("tsconfig.loop.json", JSON.stringify({ extends: "./tsconfig.loop.json" })),
      file("src/a.ts", `export const a = 1;\n`),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.deepEqual(
      (response.coverage.diagnostics ?? []).map((d) => d.code),
      ["ts_extends_cycle"],
      "the extender of the cycle is not opened, so the compiler reports no circularity of its own",
    );
    assert.equal(response.coverage.complete, false);
  });

  test("an extends that is a package name is not read as a file beside the config (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("tsconfig.json", JSON.stringify({ extends: "tsconfig", compilerOptions: bundler, include: ["src"] })),
      file("src/a.ts", `export const a = 1;\n`),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 0, JSON.stringify(response.coverage.diagnostics));
  });

  test("an extends of \"..\" names the tsconfig.json of the parent directory, so a loop through it is found (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("tsconfig.json", JSON.stringify({ extends: "./pkg/tsconfig.json", compilerOptions: bundler, include: ["src"] })),
      file("pkg/tsconfig.json", JSON.stringify({ extends: ".." })),
      file("src/a.ts", `export const a = 1;\n`),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.match(cycleDiagnostics(response)[0]?.message ?? "", /pkg\/tsconfig\.json -> tsconfig\.json -> pkg\/tsconfig\.json/, JSON.stringify(response.coverage.diagnostics));
    assert.equal(response.coverage.complete, false);
  });

  test("an extends of \"..\" in a nested directory names that directory's parent, not the repository root (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("a/tsconfig.json", JSON.stringify({ extends: "./b/tsconfig.json", compilerOptions: bundler, include: ["src"] })),
      file("a/b/tsconfig.json", JSON.stringify({ extends: ".." })),
      file("a/src/x.ts", `export const x = 1;\n`),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 1, JSON.stringify(response.coverage.diagnostics));
  });

  test("an extends of \"..\" from a base that is not named tsconfig is found too (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("tsconfig.json", JSON.stringify({ extends: "./cfg/base.json", compilerOptions: bundler, include: ["src"] })),
      file("cfg/base.json", JSON.stringify({ extends: ".." })),
      file("src/a.ts", `export const a = 1;\n`),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 1, JSON.stringify(response.coverage.diagnostics));
  });

  test("an extends of \"..\" that reaches a plain tsconfig.json is not a cycle, and from the repository root it names nothing (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("tsconfig.json", JSON.stringify({ extends: "..", compilerOptions: bundler, include: ["src"] })),
      file("pkg/tsconfig.json", JSON.stringify({ extends: "..", include: ["src"] })),
      file("src/a.ts", `export const a = 1;\n`),
      file("pkg/src/b.ts", `export const b = 1;\n`),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 0, JSON.stringify(response.coverage.diagnostics));
  });

  test("a config that extends its parent, whose field names the config's own directory, extends itself (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("pkg/package.json", JSON.stringify({ tsconfig: "./cfg" })),
      file("pkg/cfg/tsconfig.json", JSON.stringify({ extends: ".." })),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.match(cycleMessages(response)[0] ?? "", /pkg\/cfg\/tsconfig\.json -> pkg\/cfg\/tsconfig\.json/, JSON.stringify(response.coverage.diagnostics));
  });

  test("a name without .json is the .json file first, and with a trailing slash it is the directory, as tsc reads them (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("a/package.json", JSON.stringify({ tsconfig: "./sub" })),
      file("a/tsconfig.json", JSON.stringify({ extends: ".", compilerOptions: bundler })),
      file("a/sub.json", JSON.stringify({})),
      file("a/sub/tsconfig.json", JSON.stringify({ extends: "../tsconfig.json" })),
      file("b/package.json", JSON.stringify({ tsconfig: "./sub/" })),
      file("b/tsconfig.json", JSON.stringify({ extends: ".", compilerOptions: bundler })),
      file("b/sub.json", JSON.stringify({})),
      file("b/sub/tsconfig.json", JSON.stringify({ extends: "../tsconfig.json" })),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.deepEqual(cycleDiagnostics(response).map((d) => (d.path ?? "").split("/")[0]), ["b"], JSON.stringify(response.coverage.diagnostics));
  });

  test("a cycle that crosses directories through ../ is found (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("a/tsconfig.json", JSON.stringify({ extends: "../b/tsconfig.json", include: ["src"] })),
      file("b/tsconfig.json", JSON.stringify({ extends: "../a/tsconfig.json" })),
      file("a/src/x.ts", `export const x = 1;\n`),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 1, JSON.stringify(response.coverage.diagnostics));
  });

  test("a layered base that every layer shares twice is walked once per config, not once per path (#1154)", withinTenSeconds, async () => {
    const layers = 26;
    const layerConfig = (layer: number, side: string) =>
      file(
        `tsconfig.l${layer}${side}.json`,
        JSON.stringify(layer === layers ? { compilerOptions: bundler } : { extends: [`./tsconfig.l${layer + 1}a.json`, `./tsconfig.l${layer + 1}b.json`] }),
      );
    const configs = Array.from({ length: layers + 1 }, (_, layer) => ["a", "b"].map((side) => layerConfig(layer, side))).flat();
    const { response, exitCode } = await scan([
      file("tsconfig.json", JSON.stringify({ extends: ["./tsconfig.l0a.json", "./tsconfig.l0b.json"], include: ["src"] })),
      ...configs,
      file("src/a.ts", `export const a = 1;\n`),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 0, JSON.stringify(response.coverage.diagnostics));
  });

  test("a config that references a config that references a cycle is not opened either (#1154)", withinTenSeconds, async () => {
    const { response, exitCode } = await scan([
      file("a/tsconfig.json", JSON.stringify({ files: [], references: [{ path: "../b" }] })),
      file("b/tsconfig.json", JSON.stringify({ files: [], references: [{ path: "../c" }] })),
      file("c/tsconfig.json", JSON.stringify({ extends: "./tsconfig.json" })),
      file("d/tsconfig.json", JSON.stringify({ compilerOptions: bundler, include: ["src"] })),
      file("d/src/y.ts", `export const y = 1;\n`),
    ]);
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 1, JSON.stringify(response.coverage.diagnostics));
    assert.equal(response.coverage.complete, false);
  });

  test("a shared base reached by two paths is not a cycle", withinTenSeconds, async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["."],
      files: [
        file("tsconfig.json", JSON.stringify({ extends: ["./tsconfig.a.json", "./tsconfig.b.json"], include: ["src"] })),
        file("tsconfig.a.json", JSON.stringify({ extends: "./tsconfig.base.json" })),
        file("tsconfig.b.json", JSON.stringify({ extends: "./tsconfig.base.json" })),
        file("tsconfig.base.json", JSON.stringify({ compilerOptions: bundler })),
        file("src/a.ts", `export const a = 1;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    assert.equal(cycleDiagnostics(response).length, 0, JSON.stringify(response.coverage.diagnostics));
    assert.equal(response.coverage.complete, true, JSON.stringify(response.coverage));
  });
});
