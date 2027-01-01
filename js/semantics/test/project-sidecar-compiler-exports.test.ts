/**
 * What a compiler package's package.json may name to be loaded (#1199): an exports target is a file under the package, as
 * Node requires, and every module the sidecar loads has its real path under the package's real directory.
 */
import assert from "node:assert/strict";
import { cpSync, mkdtempSync, readFileSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, test } from "node:test";

import {
  API_EXPORT_PREFIX,
  DEFAULT_COMPILER_MODULE,
  DEFAULT_NATIVE_PACKAGE,
  file,
  runSidecar,
  type WireFile,
} from "./__tests__/project-sidecar-harness.js";

const PACKAGE_ROOT = fileURLToPath(new URL("..", import.meta.url));
const REAL_TS_PACKAGE_DIR = DEFAULT_COMPILER_MODULE;
const NATIVE_PACKAGE_NAME = `@typescript/typescript-${process.platform}-${process.arch}`;
const REAL_NATIVE_PACKAGE_DIR = DEFAULT_NATIVE_PACKAGE;

interface ExportRewrite {
  target: string;
  linkTo?: string;
  importsDefault?: string | string[];
}

function stageCompilerWithSyncExport(rewrite: ExportRewrite): { root: string; args: string[] } {
  const root = mkdtempSync(join(tmpdir(), "coach-ts-sidecar-exports-"));
  const packageDir = join(root, "node_modules", "typescript");
  const nativeDir = join(root, "node_modules", ...NATIVE_PACKAGE_NAME.split("/"));
  cpSync(REAL_TS_PACKAGE_DIR, packageDir, { recursive: true });
  cpSync(REAL_NATIVE_PACKAGE_DIR, nativeDir, { recursive: true });
  const manifestPath = join(packageDir, "package.json");
  const manifest = JSON.parse(readFileSync(manifestPath, "utf8")) as { exports: Record<string, unknown> };
  manifest.exports[`${API_EXPORT_PREFIX}sync`] = rewrite.target;
  if (rewrite.importsDefault) ((manifest as { imports?: Record<string, unknown> }).imports ??= {})["#enums/*"] = { types: "./dist/enums/*.enum.d.ts", default: rewrite.importsDefault };
  writeFileSync(manifestPath, JSON.stringify(manifest, null, 2));
  if (rewrite.linkTo) symlinkSync(rewrite.linkTo, join(packageDir, rewrite.target));
  return { root, args: [`--compiler-module=${packageDir}`, `--native-package=${nativeDir}`] };
}

function snapshot(): WireFile[] {
  return [
    file("tsconfig.json", JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10" } })),
    file("src/a.ts", `export const a = 1;\n`),
  ];
}

async function refusalOf(rewrite: ExportRewrite): Promise<string> {
  const { root, args } = stageCompilerWithSyncExport(rewrite);
  try {
    const { response, exitCode } = await runSidecar({ files: snapshot() }, undefined, args);
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.coverage.complete, false, JSON.stringify(response.coverage));
    return response.error?.message ?? "";
  } finally {
    rmSync(root, { recursive: true, force: true });
  }
}

describe("a compiler's exports name files under its package (#1199)", () => {
  const targets: Array<[string, string]> = [
    ["a parent segment", "../../outside.js"],
    ["a path that is not relative to the package", "/etc/outside.js"],
    ["a node_modules segment", "./node_modules/outside.js"],
    ["an encoded segment", "./%2e%2e/outside.js"],
  ];
  for (const [name, target] of targets) {
    test(`a target with ${name} is refused before anything is loaded`, async () => {
      assert.match(await refusalOf({ target }), /does not name a file inside its package/);
    });
  }

  test("an imports target that names another package is refused before anything is loaded", async () => {
    assert.match(await refusalOf({ target: "./dist/api/sync/api.js", importsDefault: "otherpkg/*.js" }), /imports do not name only files inside its package/);
  });

  test("an imports fallback that names another package is refused as a target is", async () => {
    assert.match(await refusalOf({ target: "./dist/api/sync/api.js", importsDefault: ["./dist/enums/*.js", "otherpkg/*.js"] }), /imports do not name only files inside its package/);
  });

  test("an export target with a tab inside a parent segment is refused as a parent segment is", async () => {
    assert.match(await refusalOf({ target: "./.\t./outside.js" }), /does not name a file inside its package/);
  });

  test("a target under the package that is not there is reported by the load that fails on it", async () => {
    assert.match(await refusalOf({ target: "./missing.js" }), /failed to load .* from the resolved TypeScript compiler/);
  });

  test("a target that links to a file outside the package is refused", async () => {
    const linkTo = join(REAL_TS_PACKAGE_DIR, "dist", "api", "sync", "api.js");
    assert.match(await refusalOf({ target: "./linked.js", linkTo }), /is not a file inside its package/);
  });
});
