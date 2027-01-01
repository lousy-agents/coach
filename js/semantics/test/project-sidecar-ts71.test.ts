/**
 * TypeScript 7.1.2 runs through its own adapter. It is installed apart from 7.0.2 (compilers/ts-7.1) and is not yet on
 * coach's supported list, so these specs drive the sidecar, which loads whichever compiler it is handed.
 */
import assert from "node:assert/strict";
import { chmodSync, cpSync, existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, statSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { describe, test } from "node:test";
import { fileURLToPath, pathToFileURL } from "node:url";

import { loadCompiler } from "../dist/project-sidecar/compiler-load.js";
import { stableApiSession, unstableApiSession } from "../dist/project-sidecar/compiler-session.js";
import { STANDARD_LIBRARY_MAX_BYTES, STANDARD_LIBRARY_MAX_READS } from "../dist/project-sidecar/standard-library-reader.js";
import { toVirtualPath } from "../dist/project-sidecar/vfs.js";
import { DEFAULT_COMPILER_MODULE, DEFAULT_NATIVE_PACKAGE, file, runSidecar, type WireFile } from "./__tests__/project-sidecar-harness.js";

const INSTALL = fileURLToPath(new URL("../compilers/ts-7.1/node_modules/", import.meta.url));
const NATIVE_NAME = `typescript-${process.platform}-${process.arch}`;
const TS71 = join(INSTALL, "typescript");
const TS71_NATIVE = join(INSTALL, "@typescript", NATIVE_NAME);

const analyze = async (files: WireFile[], compiler: string, native: string) => {
  const { response, exitCode } = await runSidecar({ files, roots: ["."] }, undefined, [`--compiler-module=${compiler}`, `--native-package=${native}`]);
  assert.equal(exitCode, 0, JSON.stringify(response));
  return { ...response, id: 0 };
};

const json = (value: unknown) => JSON.stringify(value);

/** Where the two versions are known to differ, each awaiting the owner's approval. */
const listedDifferences = (response: unknown): unknown => JSON.parse(json(response).replace("'es2026', ", ""));

const fixtures: Array<[string, WireFile[]]> = [
  [
    "relative, aliased, extended and unresolved imports",
    [
      file("base.json", json({ compilerOptions: { module: "nodenext", paths: { "@db/*": ["./src/db/*"] } } })),
      file("tsconfig.json", json({ extends: "./base.json", include: ["src"] })),
      file("src/db/d.ts", "export const d = 1;\n"),
      file("src/a.ts", 'import { d } from "@db/d";\nimport { b } from "./b.js";\nimport "left-pad";\nimport "./missing.js";\nexport const a = d + b;\n'),
      file("src/b.ts", "export const b = 2;\n"),
    ],
  ],
  [
    "an express route that reaches a query",
    [
      file("package.json", json({ dependencies: { express: "4.0.0", pg: "8.0.0" } })),
      file("tsconfig.json", json({ compilerOptions: { module: "commonjs", moduleResolution: "node10" }, include: ["src"] })),
      file("src/db.ts", 'import { Client } from "pg";\nexport function read(c: Client): void { c.query("select 1"); }\n'),
      file("src/routes.ts", 'import express from "express";\nimport { read } from "./db";\nconst app = express();\ndeclare const named: Array<() => void>;\napp.get("/x", (req, res) => { read(undefined as never); });\napp.get("/y", named);\n'),
    ],
  ],
  ["a config diagnostic", [file("tsconfig.json", json({ compilerOptions: { target: "nope" }, include: ["src"] })), file("src/a.ts", "export {};\n")]],
];

describe("TypeScript 7.1.2 gives the findings and coverage 7.0.2 gives (TSV-8)", () => {
  for (const [name, files] of fixtures) {
    test(name, async () => {
      assert.deepEqual(listedDifferences(await analyze(files, TS71, TS71_NATIVE)), await analyze(files, DEFAULT_COMPILER_MODULE, DEFAULT_NATIVE_PACKAGE));
    });
  }

  test("a 7.1.2 package missing a required export gives a qualified incomplete result", async () => {
    const root = mkdtempSync(join(tmpdir(), "coach-ts71-missing-"));
    try {
      const packageDir = join(root, "node_modules", "typescript");
      cpSync(TS71, packageDir, { recursive: true });
      cpSync(TS71_NATIVE, join(root, "node_modules", "@typescript", NATIVE_NAME), { recursive: true });
      const manifest = JSON.parse(readFileSync(join(packageDir, "package.json"), "utf8")) as { exports: Record<string, unknown> };
      delete manifest.exports["./fs"];
      writeFileSync(join(packageDir, "package.json"), json(manifest));

      const response = await analyze(fixtures[0]![1], packageDir, join(root, "node_modules", "@typescript", NATIVE_NAME));

      assert.equal(response.coverage.complete, false);
      assert.match(response.error?.message ?? "", /does not declare a "\.\/fs" export/);
    } finally {
      rmSync(root, { recursive: true, force: true });
    }
  });
});

type Callbacks = Record<string, unknown>;

/** The names of the callbacks that would let the compiler reach the host's filesystem at `hostFile`. */
function reachesHost(fs: Callbacks, serverFS: Record<string, symbol>, hostFile: string, hostDirectory: string): string[] {
  const call = (name: string, path: string): unknown => (fs[name] as (p: string) => unknown)(path);
  const answers: Record<string, (value: unknown) => boolean> = {
    readFile: () => call("readFile", hostFile) === undefined,
    fileExists: () => call("fileExists", hostFile) === false,
    directoryExists: () => call("directoryExists", hostDirectory) === false,
    getAccessibleEntries: () => json(call("getAccessibleEntries", hostDirectory)) === json({ files: [], directories: [] }),
    realpath: (value) => value === serverFS.identity,
    stat: (value) => value === serverFS.fakeStat,
    writeFile: (value) => value === serverFS.error,
    removeFile: (value) => value === serverFS.error,
  };
  return Object.entries(answers)
    .filter(([name, confined]) => fs[name] === undefined || fs[name] === serverFS.useOS || !confined(fs[name]))
    .map(([name]) => name);
}

describe("the 7.1.2 adapter answers every filesystem callback itself (TSV-6)", () => {
  const load = async () => {
    const compiler = await loadCompiler(pathToFileURL(`${TS71}/`));
    const fs = compiler.confineFileSystem({ [toVirtualPath("src/a.ts")]: "export {};\n" }, () => null) as unknown as Callbacks;
    const module = (await import(pathToFileURL(join(TS71, "dist", "api", "fs.js")).href)) as { serverFS: Record<string, symbol> };
    const callbacks = (await import(pathToFileURL(join(TS71, "dist", "api", "fsCallbacks.js")).href)) as {
      configureFileSystemCallbacks(fs: unknown): unknown;
    };
    return { fs, serverFS: module.serverFS, callbacks };
  };
  const hostDirectory = fileURLToPath(new URL(".", import.meta.url)).replace(/\/$/, "");
  const hostFile = fileURLToPath(import.meta.url);

  test("none of them reaches the host", async () => {
    const { fs, serverFS } = await load();
    assert.deepEqual(reachesHost(fs, serverFS, hostFile, hostDirectory), []);
  });

  for (const name of ["readFile", "fileExists", "directoryExists", "getAccessibleEntries", "realpath", "stat", "writeFile", "removeFile"]) {
    test(`switching ${name} to the host is seen, as is leaving it out`, async () => {
      const { fs, serverFS } = await load();
      assert.deepEqual(reachesHost({ ...fs, [name]: serverFS.useOS }, serverFS, hostFile, hostDirectory), [name]);
      assert.deepEqual(reachesHost({ ...fs, [name]: undefined }, serverFS, hostFile, hostDirectory), [name]);
    });
  }

  test("the compiler's interface has no callback the adapter leaves out", async () => {
    const { fs, serverFS, callbacks } = await load();
    const known: string[] = [];
    callbacks.configureFileSystemCallbacks(
      new Proxy({}, { get: (_, name) => (known.push(String(name)), serverFS.useOS) }),
    );
    assert.ok(known.length >= 8, known.join());
    assert.deepEqual(known.filter((name) => fs[name] === undefined), []);
    assert.deepEqual(Object.keys(fs).filter((name) => !known.includes(name)), []);
  });
});

describe("on 7.1.2 nothing outside the snapshot is read and nothing but the validated compiler runs (TSV-6, TSV-7)", () => {
  test("planted files stay unread, and a decoy compiler never runs", async () => {
    const outside = mkdtempSync(join(tmpdir(), "coach-ts71-outside-"));
    try {
      const marker = join(outside, "ran");
      const run = join(outside, "run.sh");
      writeFileSync(run, `#!/bin/sh\ntouch ${marker}\n`);
      chmodSync(run, 0o755);
      mkdirSync(join(outside, "types", "decoy"), { recursive: true });
      writeFileSync(join(outside, "types", "decoy", "index.d.ts"), "declare const planted: number;\n");
      writeFileSync(join(outside, "secret.ts"), "export const secret = 1;\n");
      writeFileSync(join(outside, "base.json"), json({ compilerOptions: { target: "nope" } }));
      const installed = join(outside, "node_modules", "typescript");
      cpSync(TS71, installed, { recursive: true });
      cpSync(TS71_NATIVE, join(outside, "node_modules", "@typescript", NATIVE_NAME), { recursive: true });
      const decoy = join(installed, "node_modules", "@typescript", NATIVE_NAME, "lib");
      mkdirSync(decoy, { recursive: true });
      cpSync(run, join(decoy, "tsc"));
      // 7.1.2's own lookup takes a platform package only if it has a manifest, so without one the decoy could not be picked.
      cpSync(join(TS71_NATIVE, "package.json"), join(decoy, "..", "package.json"));
      const up = `../../..${outside}`;

      const response = await analyze(
        [
          file("tsconfig.json", json({
            extends: join(outside, "base.json"),
            compilerOptions: { module: "nodenext", typeRoots: [join(outside, "types")], types: ["decoy"], paths: { "@out/*": [`${outside}/*`, `${up}/*`] } },
            include: ["src", join(outside, "secret.ts")],
          })),
          file("src/a.ts", `/// <reference path="${outside}/secret.ts" />\nimport "${outside}/secret";\nimport "@out/secret";\nimport "${up}/secret";\n`),
        ],
        installed,
        join(outside, "node_modules", "@typescript", NATIVE_NAME),
      );

      assert.equal(response.error, undefined, json(response));
      assert.equal(existsSync(marker), false);
      assert.deepEqual((response.import_edges ?? []).filter((edge) => edge.resolution === "snapshot"), []);
      assert.ok(!(response.coverage.diagnostics ?? []).some((d) => /Argument for '--target'/.test(d.message)), "the outside base config was read");
    } finally {
      rmSync(outside, { recursive: true, force: true });
    }
  });
});

describe("7.1.2's standard library fits the read bounds, and reaches the compiler only through the bounded reader (TSV-6)", () => {
  test("its declaration files are within the count and size bounds", () => {
    const sizes = readdirSync(join(TS71_NATIVE, "lib")).filter((name) => /^lib(\.[a-z0-9]+)*\.d\.ts$/.test(name)).map((name) => statSync(join(TS71_NATIVE, "lib", name)).size);

    assert.ok(sizes.length > 100 && sizes.length <= STANDARD_LIBRARY_MAX_READS, `${sizes.length} files`);
    assert.ok(Math.max(...sizes) <= STANDARD_LIBRARY_MAX_BYTES, `${Math.max(...sizes)} bytes`);
  });

  test("a read the snapshot does not hold goes to the reader it was given", async () => {
    const compiler = await loadCompiler(pathToFileURL(`${TS71}/`));
    const asked: string[] = [];
    const fs = compiler.confineFileSystem({}, (name) => (asked.push(name), null)) as unknown as { readFile(name: string): unknown };

    assert.equal(fs.readFile("/elsewhere/lib.es5.d.ts"), undefined);
    assert.deepEqual(asked, ["/elsewhere/lib.es5.d.ts"]);
  });
});

type Session = typeof stableApiSession | typeof unstableApiSession;

describe("a compiler session is started with the snapshot and the validated compiler, and nothing else (TSV-7)", () => {
  // A content mapper runs only under an option such as runExternalCode, so the exact options are what keeps one from running.
  for (const [version, session] of [["7.0.2", unstableApiSession], ["7.1.2", stableApiSession]] as Array<[string, Session]>) {
    test(`the ${version} session passes exactly fs and tsserverPath`, () => {
      const passed: Array<Record<string, unknown>> = [];
      class Recorder {
        constructor(options: Record<string, unknown>) {
          passed.push(options);
        }
        close(): void {}
      }
      const fs = {};

      (session as unknown as (ctor: unknown) => (fs: unknown, tsserverPath: string) => unknown)(Recorder)(fs, "/validated/tsc");

      assert.deepStrictEqual(passed, [{ fs, tsserverPath: "/validated/tsc" }]);
      assert.equal(passed[0]!["fs"], fs);
    });
  }
});
