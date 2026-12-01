/**
 * TypeScript's module-specific extensions, .mts and .cts, are sources like .ts (#1065, Task B): a project lists them, the
 * sidecar analyses them, an import written with the emitted extension (.mjs, .cjs) resolves to them, and the rules that
 * read project files see them. Each row writes the same shape the .ts rows of project-sidecar.test.ts write.
 */
import assert from "node:assert/strict";
import { describe, test } from "node:test";

import { edgesTo, file, runSidecar, type WireFile, type WireResponse } from "./__tests__/project-sidecar-harness.js";

interface WireRootScope {
  root: string;
  candidate_files: number;
  analyzed_files: number;
  analyzed_paths?: string[];
  unanalyzed_paths?: string[];
  unlisted_paths?: string[];
}

function rootScopes(response: WireResponse): WireRootScope[] {
  return (response as unknown as { root_scopes?: WireRootScope[] }).root_scopes ?? [];
}

const compilerOptions = { module: "commonjs", moduleResolution: "node10" };

function tsconfig(include?: string[]): WireFile {
  return file("tsconfig.json", JSON.stringify(include === undefined ? { compilerOptions } : { compilerOptions, include }));
}

describe(".mts and .cts are listed and analysed (#1065)", () => {
  test("a project that includes a directory lists its .mts and .cts files, and analyses them", async () => {
    const { response, exitCode } = await runSidecar({
      roots: ["."],
      files: [
        tsconfig(["src"]),
        file("src/a.ts", `export const a = 1;\n`),
        file("src/m.mts", `import { a } from "./a";\nexport const m = a;\n`),
        file("src/c.cts", `import { a } from "./a";\nexport const c = a;\n`),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    const [scope] = rootScopes(response);
    assert.deepEqual(scope?.analyzed_paths, ["src/a.ts", "src/c.cts", "src/m.mts"], JSON.stringify(scope));
    assert.equal(scope?.unanalyzed_paths, undefined, JSON.stringify(scope));
    assert.equal(response.coverage.counts?.files_analyzed, 3, JSON.stringify(response.coverage));
    assert.deepEqual(
      (response.import_edges ?? []).map((e) => e.from).sort(),
      ["file:src/c.cts", "file:src/m.mts"],
      `an import in each file is an edge from it: ${JSON.stringify(response.import_edges)}`,
    );
  });

  test("a .mts that no include lists is named unlisted, as a .ts is", async () => {
    const { response } = await runSidecar({
      roots: ["."],
      files: [
        tsconfig(["src/a.ts"]),
        file("src/a.ts", `export const a = 1;\n`),
        file("src/left-out.mts", `export const b = 1;\n`),
        file("src/left-out.cts", `export const c = 1;\n`),
      ],
    });

    assert.deepEqual(rootScopes(response)[0]?.unlisted_paths, ["src/left-out.cts", "src/left-out.mts"], JSON.stringify(rootScopes(response)));
  });

  test("sources that are only .mts, with no tsconfig.json, are a source with no project config", async () => {
    const { response } = await runSidecar({ files: [file("src/a.mts", `export const a = 1;\n`)] });

    assert.equal(response.coverage.complete, false, JSON.stringify(response.coverage));
    assert.ok(response.coverage.diagnostics?.some((d) => d.code === "ts_no_project_config"), JSON.stringify(response.coverage));
  });
});

describe("an import written with the emitted extension resolves to the .mts or .cts source (#1065)", () => {
  const files = [
    tsconfig(["src"]),
    file("src/m.mts", `export const m = 1;\n`),
    file("src/c.cts", `export const c = 1;\n`),
    file("src/use.ts", `import { m } from "./m.mjs";\nimport { c } from "./c.cjs";\nexport const u = [m, c];\n`),
  ];

  test("with bindings, where the checker resolves it", async () => {
    const { response } = await runSidecar({ roots: ["."], files });

    assert.equal(edgesTo(response, "file:src/m.mts").length, 1, JSON.stringify(response.import_edges));
    assert.equal(edgesTo(response, "file:src/c.cts").length, 1, JSON.stringify(response.import_edges));
  });

  test("as a require call, which only the sidecar's own resolution reads", async () => {
    const { response } = await runSidecar({
      roots: ["."],
      files: [
        tsconfig(["src"]),
        file("src/m.mts", `export const m = 1;\n`),
        file("src/c.cts", `export const c = 1;\n`),
        file("src/use.ts", `declare const require: (specifier: string) => unknown;\nexport const loaded = [require("./m.mjs"), require("./c.cjs")];\n`),
      ],
    });

    assert.equal(edgesTo(response, "file:src/m.mts").length, 1, JSON.stringify(response.import_edges));
    assert.equal(edgesTo(response, "file:src/c.cts").length, 1, JSON.stringify(response.import_edges));
  });

  test("an .mjs import with no .mts behind it stays unresolved", async () => {
    const { response } = await runSidecar({
      roots: ["."],
      files: [tsconfig(["src"]), file("src/use.ts", `import "./gone.mjs";\n`)],
    });

    assert.equal(edgesTo(response, "unresolved:./gone.mjs").length, 1, JSON.stringify(response.import_edges));
  });
});

describe("the reachability rules read an .mts file (#1065)", () => {
  test("a route registered in an .mts file reaches a query, as in a .ts file", async () => {
    const { response, exitCode } = await runSidecar({
      files: [
        tsconfig(),
        file("vendor/prisma-client/package.json", JSON.stringify({ name: "@prisma/client", main: "index" })),
        file(
          "vendor/prisma-client/index.ts",
          `export class PrismaClient {\n  user = {\n    findMany(): Promise<unknown[]> {\n      return Promise.resolve([]);\n    },\n  };\n}\n`,
        ),
        file("src/db.ts", `import { PrismaClient } from "@prisma/client";\nexport const prisma = new PrismaClient();\n`),
        file(
          "src/app.mts",
          [
            `import { prisma } from "./db.js";`,
            `interface App {`,
            `  get(path: string, handler: (req: unknown, res: unknown) => void): void;`,
            `}`,
            `declare const app: App;`,
            `export async function getUsers(req: unknown, res: unknown): Promise<void> {`,
            `  const users = await prisma.user.findMany();`,
            `  console.log(users, req, res);`,
            `}`,
            `app.get("/users", getUsers);`,
            ``,
          ].join("\n"),
        ),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));

    const resolved = (response.reachability_facts ?? []).filter((f) => f.source.endsWith("#getUsers"));
    assert.equal(resolved.length, 1, JSON.stringify(response.reachability_facts));
    assert.equal(resolved[0]?.source, "file:src/app.mts#getUsers", JSON.stringify(resolved[0]));
    assert.equal(resolved[0]?.sink, "(PrismaClient).findMany", JSON.stringify(resolved[0]));
  });
});
