/**
 * A Prisma data-layer call is recognised by where its client comes from, never by what it is called, when @prisma/client's
 * types are not in the snapshot (#1185): `new PrismaClient()` of an import of @prisma/client that a package.json declares, held
 * by a const, however many first-party modules the client passes through up to ORIGIN_HOP_CAP. Types decide wherever they
 * resolve. The route side is a locally declared app here, so these rows isolate the sink side.
 */
import assert from "node:assert/strict";
import { describe, test } from "node:test";

import { file, runSidecar, type WireFile, type WireResponse } from "./__tests__/project-sidecar-harness.js";

const FRAMEWORK_TYPES_CODE = "ts_reachability_framework_types_unavailable";
const UNRESOLVED_TYPE_CODE = "ts_reachability_unresolved_type_gap";
const SOURCE = "file:src/routes.ts#get /users";

const MANIFEST = file("package.json", JSON.stringify({ dependencies: { "@prisma/client": "^6.19.0" } }));
const TSCONFIG = file("tsconfig.json", JSON.stringify({ compilerOptions: { module: "commonjs", moduleResolution: "node10", esModuleInterop: true, strict: true } }));
const APP = "interface App {\n  get(path: string, handler: (req: unknown, res: unknown) => unknown): void;\n}\ndeclare const app: App;\n";

function routes(head: string, call = "await prisma.user.findMany()"): WireFile {
  return file("src/routes.ts", `${head}\n${APP}\napp.get("/users", async (req: unknown, res: unknown) => {\n  console.log(req, res, ${call});\n});\n`);
}

function database(source: string): WireFile {
  return file("src/db.ts", source);
}

const FROM_DB = 'import { prisma } from "./db";';
const CLIENT_IN_DB = database('import { PrismaClient } from "@prisma/client";\nexport const prisma = new PrismaClient();\n');

async function scan(files: WireFile[], withManifest = true): Promise<WireResponse> {
  const { response, exitCode } = await runSidecar({ files: [...(withManifest ? [MANIFEST] : []), TSCONFIG, ...files] });
  assert.equal(exitCode, 0, JSON.stringify(response));
  assert.equal(response.error, undefined, JSON.stringify(response));
  return response;
}

function sinks(response: WireResponse): string[] {
  return (response.reachability_facts ?? []).filter((fact) => fact.source === SOURCE).map((fact) => fact.sink);
}

function codes(response: WireResponse): string[] {
  return (response.coverage.diagnostics ?? []).map((diagnostic) => diagnostic.code);
}

describe("a Prisma call recognised by the origin of its client, with @prisma/client's types not in the snapshot (#1185)", () => {
  for (const [form, files, sink] of [
    ["a client a const holds in another module", [CLIENT_IN_DB, routes(FROM_DB)], "(PrismaClient).findMany"],
    ["a raw query on the client itself", [CLIENT_IN_DB, routes(FROM_DB, "await prisma.$queryRaw(`select 1`)")], "(PrismaClient).$queryRaw"],
    [
      "a client imported under another name",
      [database('import { PrismaClient as Database } from "@prisma/client";\nexport const prisma = new Database();\n'), routes(FROM_DB)],
      "(PrismaClient).findMany",
    ],
    [
      "a client made through a namespace import",
      [database('import * as orm from "@prisma/client";\nexport const prisma = new orm.PrismaClient();\n'), routes(FROM_DB)],
      "(PrismaClient).findMany",
    ],
    [
      "a client made from a require",
      [database('declare function require(name: string): any;\nconst { PrismaClient } = require("@prisma/client");\nexport const prisma = new PrismaClient();\n'), routes(FROM_DB)],
      "(PrismaClient).findMany",
    ],
    [
      "a client held through the singleton idiom",
      [
        database(
          'import { PrismaClient } from "@prisma/client";\nconst globalForPrisma = globalThis as unknown as { prisma?: PrismaClient };\nexport const prisma = globalForPrisma.prisma ?? new PrismaClient();\n',
        ),
        routes(FROM_DB),
      ],
      "(PrismaClient).findMany",
    ],
    [
      "a client made in the file that calls it",
      [routes('import { PrismaClient } from "@prisma/client";\nconst prisma = new PrismaClient();')],
      "(PrismaClient).findMany",
    ],
    [
      "a client that is an alias of another",
      [database('import { PrismaClient } from "@prisma/client";\nconst created = new PrismaClient();\nexport const prisma = created;\n'), routes(FROM_DB)],
      "(PrismaClient).findMany",
    ],
  ] as const) {
    test(`red: ${form} makes its calls data-layer calls`, async () => {
      const response = await scan([...files]);

      assert.deepEqual(sinks(response), [sink], JSON.stringify(response.coverage));
      assert.deepEqual(
        (response.reachability_facts ?? []).map((fact) => fact.confidence),
        ["specifier_matched"],
      );
      assert.equal(codes(response).includes(FRAMEWORK_TYPES_CODE), false, JSON.stringify(response.coverage));
    });
  }

  test("red: a client a first-party module re-exports is a data-layer client, and the re-export keeps the cause, since what else imports it is not read", async () => {
    const response = await scan([
      file("src/lib.ts", 'export { PrismaClient } from "@prisma/client";\n'),
      database('import { PrismaClient } from "./lib";\nexport const prisma = new PrismaClient();\n'),
      routes(FROM_DB),
    ]);

    assert.deepEqual(sinks(response), ["(PrismaClient).findMany"], JSON.stringify(response.coverage));
    assert.ok(codes(response).includes(FRAMEWORK_TYPES_CODE), JSON.stringify(response.coverage));
  });

  test("red: a client the chain of re-exports is too long to follow is a gap, not a clean search", async () => {
    const chain = [file("src/lib0.ts", 'export { PrismaClient } from "@prisma/client";\n')];
    for (let i = 1; i <= 9; i++) chain.push(file(`src/lib${i}.ts`, `export { PrismaClient } from "./lib${i - 1}";\n`));

    const response = await scan([...chain, database('import { PrismaClient } from "./lib9";\nexport const prisma = new PrismaClient();\n'), routes(FROM_DB)]);

    assert.deepEqual(sinks(response), []);
    const gaps = (response.coverage.diagnostics ?? []).filter((diagnostic) => diagnostic.code === UNRESOLVED_TYPE_CODE);
    assert.equal(gaps.length, 1, JSON.stringify(response.coverage));
    assert.match(gaps[0]?.message ?? "", /re-exports/);
  });

  for (const [form, files] of [
    ["a client that is a parameter", [routes("", "await (undefined as unknown as { user: { findMany(): unknown } }).user.findMany()")]],
    ["a class that is not from the package", [database("class PrismaClient {\n  user = { findMany: () => [] };\n}\nexport const prisma = new PrismaClient();\n"), routes(FROM_DB)]],
    ["a client from another package", [database('import { PrismaClient } from "other-orm";\nexport const prisma = new PrismaClient();\n'), routes(FROM_DB)]],
    ["a method the registry does not name", [CLIENT_IN_DB, routes(FROM_DB, "await prisma.$connect()")]],
    ["a map's delete beside the client", [CLIENT_IN_DB, routes(FROM_DB, "new Map<string, string>().delete('a')")]],
    [
      "a client a function returns",
      [database('import { PrismaClient } from "@prisma/client";\nexport function make() {\n  return new PrismaClient();\n}\nexport const prisma = make();\n'), routes(FROM_DB)],
    ],
    [
      "a client the transaction callback is handed",
      [CLIENT_IN_DB, routes(FROM_DB, "await prisma.$transaction(async (tx: any) => tx.user.create({}))")],
    ],
  ] as const) {
    test(`guard: ${form} is not a data-layer call`, async () => {
      const response = await scan([...files]);

      assert.deepEqual(sinks(response), []);
    });
  }

  test("guard: an import of @prisma/client that no package.json declares is not recognised, as an unresolved alias could be first-party code", async () => {
    const response = await scan([CLIENT_IN_DB, routes(FROM_DB)], false);

    assert.deepEqual(sinks(response), []);
    assert.ok(codes(response).includes(FRAMEWORK_TYPES_CODE), JSON.stringify(response.coverage));
  });

  test("guard: @prisma/client's types in the snapshot decide, and the fact is resolved_direct", async () => {
    const response = await scan([
      file("vendor/prisma-client/package.json", JSON.stringify({ name: "@prisma/client", main: "index" })),
      file("vendor/prisma-client/index.ts", "export class PrismaClient {\n  user = {\n    findMany(): Promise<unknown[]> {\n      return Promise.resolve([]);\n    },\n  };\n}\n"),
      CLIENT_IN_DB,
      routes(FROM_DB),
    ]);

    assert.deepEqual(sinks(response), ["(PrismaClient).findMany"]);
    assert.deepEqual(
      (response.reachability_facts ?? []).map((fact) => fact.confidence),
      ["resolved_direct"],
    );
    assert.equal(codes(response).includes(FRAMEWORK_TYPES_CODE), false);
  });
});

describe("the framework-types cause for @prisma/client stays where recognition by origin does not reach (#1185)", () => {
  for (const [form, source] of [
    ["a client type a constructor is handed", 'import type { PrismaClient } from "@prisma/client";\nexport class Users {\n  constructor(private readonly db: PrismaClient) {}\n}\n'],
    ["a client a function returns", 'import { PrismaClient } from "@prisma/client";\nexport function make() {\n  return new PrismaClient();\n}\n'],
    ["a barrel that re-exports everything", 'export * from "@prisma/client";\n'],
    ["a default import", 'import prisma from "@prisma/client";\nexport const client = prisma;\n'],
    ["a client extended in place", 'import { PrismaClient } from "@prisma/client";\nexport const prisma = new PrismaClient().$extends({});\n'],
  ] as const) {
    test(`guard: ${form} keeps the cause, since calls through it were not searched`, async () => {
      const response = await scan([database(source), routes('import { prisma } from "./db";', "1")]);

      assert.ok(codes(response).includes(FRAMEWORK_TYPES_CODE), JSON.stringify(response.coverage));
    });
  }

  test("guard: a file that imports only the Prisma namespace and enums, and a client made and held by a const, raises no cause", async () => {
    const response = await scan([
      database('import { PrismaClient, Prisma } from "@prisma/client";\nexport const prisma = new PrismaClient();\nexport type Where = Prisma.UserWhereInput;\n'),
      routes(FROM_DB),
    ]);

    assert.equal(codes(response).includes(FRAMEWORK_TYPES_CODE), false, JSON.stringify(response.coverage));
  });
});
