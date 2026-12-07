/**
 * An Express application is recognised by where its binding comes from, never by what it is called, when express's types are
 * not in the snapshot (#1185): an import of express however it is named, through up to ORIGIN_HOP_CAP first-party re-exports.
 * Types decide whenever they resolve, so a workspace package or a path alias named express is never matched by its specifier.
 *
 * Prisma is vendored here, so these rows isolate the route side; the sink side has its own rows.
 */
import assert from "node:assert/strict";
import { describe, test } from "node:test";

import { file, runSidecar, type WireFile, type WireResponse } from "./__tests__/project-sidecar-harness.js";

const HOP_CAP_CODE = "ts_reachability_specifier_hop_cap_gap";
const FRAMEWORK_TYPES_CODE = "ts_reachability_framework_types_unavailable";
const SOURCE = "file:src/routes.ts#get /users";

const MANIFEST = file("package.json", JSON.stringify({ dependencies: { express: "^5.1.0", "@prisma/client": "^6.19.0" } }));
const TSCONFIG = file("tsconfig.json", JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10", esModuleInterop: true, strict: true } }));

const VENDORED_PRISMA: WireFile[] = [
  file("vendor/prisma-client/package.json", JSON.stringify({ name: "@prisma/client", main: "index" })),
  file("vendor/prisma-client/index.ts", "export class PrismaClient {\n  user = {\n    findMany(): Promise<unknown[]> {\n      return Promise.resolve([]);\n    },\n  };\n}\n"),
];

const DB = file("src/db.ts", 'import { PrismaClient } from "@prisma/client";\nexport const prisma = new PrismaClient();\n');

function routes(head: string, receiver = "app"): WireFile {
  return file(
    "src/routes.ts",
    `${head}\nimport { prisma } from "./db";\n\n${receiver}.get("/users", async (req: unknown, res: unknown) => {\n  console.log(req, res, await prisma.user.findMany());\n});\n`,
  );
}

interface ScanOptions {
  readonly withManifest?: boolean;
  readonly tsconfig?: WireFile;
}

async function scan(files: WireFile[], options: ScanOptions = {}): Promise<WireResponse> {
  const { withManifest = true, tsconfig = TSCONFIG } = options;
  const { response, exitCode } = await runSidecar({ files: [...(withManifest ? [MANIFEST] : []), tsconfig, DB, ...VENDORED_PRISMA, ...files] });
  assert.equal(exitCode, 0, JSON.stringify(response));
  assert.equal(response.error, undefined, JSON.stringify(response));
  return response;
}

function sources(response: WireResponse): string[] {
  return (response.reachability_facts ?? []).map((fact) => fact.source);
}

function codes(response: WireResponse): string[] {
  return (response.coverage.diagnostics ?? []).map((diagnostic) => diagnostic.code);
}

/** A first-party chain: src/app/app0.ts creates the app, and each later module re-exports the one before it. */
function reexportChain(hops: number): WireFile[] {
  const files = [file("src/app/app0.ts", 'import express from "express";\nexport const app = express();\n')];
  for (let i = 1; i <= hops; i++) files.push(file(`src/app/app${i}.ts`, `export { app } from "./app${i - 1}";\n`));
  return files;
}

describe("an Express application recognised by the origin of its binding, with express's types not in the snapshot (#1185)", () => {
  for (const [form, head] of [
    ["a default import", 'import express from "express";\nconst app = express();'],
    ["a default import under another name", 'import web from "express";\nconst app = web();'],
    ["a namespace import", 'import * as express from "express";\nconst app = express();'],
    ["an import = require", 'import express = require("express");\nconst app = express();'],
    ["a require held in a variable", 'declare function require(name: string): any;\nconst express = require("express");\nconst app = express();'],
    ["express.Router()", 'import express from "express";\nconst app = express.Router();'],
    ["a named Router import", 'import { Router } from "express";\nconst app = Router();'],
    ["a named Router import under another name", 'import { Router as makeRouter } from "express";\nconst app = makeRouter();'],
    ["a Router destructured from a require", 'declare function require(name: string): any;\nconst { Router } = require("express");\nconst app = Router();'],
    ["an alias of an application", 'import express from "express";\nconst created = express();\nconst app = created;'],
    ["the call itself as the receiver", 'import express from "express";'],
  ] as const) {
    test(`red: ${form} makes what it names an Express application`, async () => {
      const receiver = form === "the call itself as the receiver" ? "express()" : "app";

      const response = await scan([routes(head, receiver)]);

      assert.deepEqual(sources(response), [SOURCE], JSON.stringify(response.coverage));
      assert.equal(codes(response).includes(FRAMEWORK_TYPES_CODE), false, JSON.stringify(response.coverage));
    });
  }

  test("red: a first-party module that re-exports express under another name is a route to express", async () => {
    const response = await scan([
      file("src/lib.ts", 'export { default as web } from "express";\n'),
      routes('import { web } from "./lib";\nconst app = web();'),
    ]);

    assert.deepEqual(sources(response), [SOURCE], JSON.stringify(response.coverage));
  });

  for (const hops of [0, 1, 2, 8]) {
    test(`red: an application ${hops} first-party re-exports away from express() is followed`, async () => {
      const response = await scan([...reexportChain(hops), routes(`import { app } from "./app/app${hops}";`)]);

      assert.deepEqual(sources(response), [SOURCE], JSON.stringify(response.coverage));
      assert.equal(codes(response).includes(HOP_CAP_CODE), false, JSON.stringify(response.coverage));
    });
  }

  test("red: an application one re-export past the hop cap is a gap, not a route and not a clean search", async () => {
    const response = await scan([...reexportChain(9), routes('import { app } from "./app/app9";')]);

    assert.deepEqual(sources(response), []);
    const gaps = (response.coverage.diagnostics ?? []).filter((diagnostic) => diagnostic.code === HOP_CAP_CODE);
    assert.equal(gaps.length, 1, JSON.stringify(response.coverage));
    assert.equal(gaps[0]?.path, "src/routes.ts");
    assert.match(gaps[0]?.message ?? "", /src\/routes\.ts: app\.get\("\/users"\) at line \d+/);
  });

  test("red: an application exported as the default is followed", async () => {
    const response = await scan([
      file("src/app/main.ts", 'import express from "express";\nconst app = express();\nexport default app;\n'),
      routes('import app from "./app/main";'),
    ]);

    assert.deepEqual(sources(response), [SOURCE], JSON.stringify(response.coverage));
  });

  for (const [form, files, head, tsconfig] of [
    [
      "a function declared in the project that is called express",
      [],
      'declare const library: any;\nfunction express() {\n  return library.make();\n}\nconst app = express();',
      TSCONFIG,
    ],
    ["a Router from a package that is not express", [], 'import { Router } from "some-router";\nconst app = Router();', TSCONFIG],
    ["a require whose argument is not a literal", [], 'declare function require(name: string): any;\nconst name = ["ex", "press"].join("");\nconst express = require(name);\nconst app = express();', TSCONFIG],
    [
      "a workspace package named express that the snapshot resolves",
      [
        file("packages/express/package.json", JSON.stringify({ name: "express", main: "index" })),
        file("packages/express/index.ts", "export interface App {\n  listen(port: number): void;\n}\nexport default function express(): App {\n  return { listen(): void {} };\n}\n"),
      ],
      'import express from "express";\nconst app: any = express();',
      TSCONFIG,
    ],
    [
      "a paths alias named express that the snapshot resolves",
      [file("src/lib/express.ts", "export default function express(): unknown {\n  return {};\n}\n")],
      'import express from "express";\nconst app: any = express();',
      file("tsconfig.json", JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10", esModuleInterop: true, baseUrl: ".", paths: { express: ["src/lib/express.ts"] } } })),
    ],
  ] as const) {
    test(`guard: ${form} is not an Express application`, async () => {
      const response = await scan([...files, routes(head)], { tsconfig });

      assert.deepEqual(sources(response), []);
      assert.equal(codes(response).includes(HOP_CAP_CODE), false, JSON.stringify(response.coverage));
    });
  }

  test("guard: an import of express that no package.json declares is not recognised, as an unresolved alias could be first-party code", async () => {
    const response = await scan([routes('import express from "express";\nconst app = express();')], { withManifest: false });

    assert.deepEqual(sources(response), []);
    assert.ok(codes(response).includes(FRAMEWORK_TYPES_CODE), JSON.stringify(response.coverage));
  });

  test("guard: express's types in the snapshot decide, and the route is the one the types found", async () => {
    const response = await scan([
      file("vendor/express/package.json", JSON.stringify({ name: "express", main: "index" })),
      file("vendor/express/index.ts", "export interface Express {\n  get(path: string, handler: (req: unknown, res: unknown) => unknown): void;\n}\nexport default function express(): Express {\n  return { get(): void {} };\n}\n"),
      routes('import express from "express";\nconst app = express();'),
    ]);

    assert.deepEqual(sources(response), [SOURCE], JSON.stringify(response.coverage));
    assert.deepEqual(
      (response.reachability_facts ?? []).map((fact) => fact.confidence),
      ["resolved_direct"],
    );
    assert.equal(codes(response).includes(FRAMEWORK_TYPES_CODE), false);
  });
});

describe("the framework-types cause stays where recognition by origin does not reach (#1185)", () => {
  for (const [form, head] of [
    ["a router handed to a registering function as a parameter", 'import type { Router } from "express";\nfunction register(router: Router): void {\n  router.get("/users", async () => undefined);\n}\nregister(undefined as never);\nconst app = { get(): void {} };'],
    ["an application passed to a first-party function", 'import express from "express";\ndeclare function register(app: unknown): void;\nconst app = express();\nregister(app);'],
  ] as const) {
    test(`guard: ${form} keeps the cause, since routes registered there were not searched`, async () => {
      const response = await scan([routes(head)]);

      assert.ok(codes(response).includes(FRAMEWORK_TYPES_CODE), JSON.stringify(response.coverage));
    });
  }

  test("guard: an application that is only used as a receiver, mounted, listened on and exported raises no cause", async () => {
    const response = await scan([
      file("src/sub.ts", 'import express from "express";\nexport const sub = express.Router();\n'),
      routes('import express from "express";\nimport { sub } from "./sub";\nconst app = express();\napp.use(express.json());\napp.use("/sub", sub);\napp.listen(3000);\nexport { app };'),
    ]);

    assert.equal(codes(response).includes(FRAMEWORK_TYPES_CODE), false, JSON.stringify(response.coverage));
  });
});
