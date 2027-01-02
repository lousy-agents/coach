/**
 * TypeScript 7 removed `baseUrl`, so its checker resolves neither a `paths` target anchored on it nor a bare specifier it
 * alone would find. A project that still declares it (typically on TypeScript 5 or earlier) keeps those imports as layer
 * edges (#1632, ALIAS-1), and where coach cannot follow one, coverage is not complete (ALIAS-2).
 */
import assert from "node:assert/strict";
import { describe, test } from "node:test";

import { file, runSidecar, type WireFile, type WireResponse } from "./__tests__/project-sidecar-harness.js";

const CAUSE = "ts_base_url_unresolved_import";
const DB = file("src/infra/db.ts", "export const db = 1;\n");

function tsconfig(value: object, path = "tsconfig.json"): WireFile {
  return file(path, JSON.stringify(value));
}

async function scan(importer: string, ...configs: WireFile[]): Promise<WireResponse> {
  const { response, exitCode } = await runSidecar({ files: [DB, file("src/domain/a.ts", importer), ...configs] });
  assert.equal(exitCode, 0, JSON.stringify(response));
  assert.equal(response.error, undefined, JSON.stringify(response));
  return response;
}

function targets(response: WireResponse): string[] {
  return (response.import_edges ?? []).map((edge) => edge.to).sort();
}

function causes(response: WireResponse): string[] {
  return (response.coverage.diagnostics ?? []).filter((d) => d.code === CAUSE).map((d) => d.message);
}

const FORMS: ReadonlyArray<readonly [string, string, WireFile[]]> = [
  ["baseUrl alone", "infra/db", [tsconfig({ compilerOptions: { baseUrl: "src" } })]],
  ["baseUrl with paths", "@/infra/db", [tsconfig({ compilerOptions: { baseUrl: "src", paths: { "@/*": ["*"] } } })]],
  [
    "baseUrl and paths inherited through extends",
    "@/infra/db",
    [tsconfig({ extends: "./config/base.json" }), tsconfig({ compilerOptions: { baseUrl: "../src", paths: { "@/*": ["*"] } } }, "config/base.json")],
  ],
  [
    "baseUrl alone inherited through extends",
    "infra/db",
    [tsconfig({ extends: "./config/base.json" }), tsconfig({ compilerOptions: { baseUrl: "../src" } }, "config/base.json")],
  ],
  [
    "paths declared over an inherited baseUrl",
    "@/db",
    [tsconfig({ extends: "./config/base.json", compilerOptions: { paths: { "@/*": ["infra/*"] } } }), tsconfig({ compilerOptions: { baseUrl: "../src" } }, "config/base.json")],
  ],
  [
    "a ./ paths target, which baseUrl anchors rather than the config's directory",
    "@/db",
    [tsconfig({ compilerOptions: { baseUrl: "src", paths: { "@/*": ["./infra/*"] } } })],
  ],
];

describe("imports written through baseUrl are edges to the files they name (ALIAS-1, #1632)", () => {
  for (const [form, specifier, configs] of FORMS) {
    test(`ALIAS-1: ${form}`, async () => {
      const response = await scan(`import "${specifier}";\n`, ...configs);

      assert.deepEqual(targets(response), ["file:src/infra/db.ts"]);
      assert.deepEqual(causes(response), []);
    });
  }

  test("ALIAS-2: a package the project does not hold stays external, and coverage stays complete", async () => {
    const response = await scan('import "express";\nimport "@scope/pkg/sub";\n', tsconfig({ compilerOptions: { baseUrl: "src", paths: { "@/*": ["*"] } } }));

    assert.deepEqual(targets(response), ["external:@scope/pkg/sub", "external:express"]);
    assert.deepEqual(causes(response), []);
    assert.equal(response.coverage.complete, true, JSON.stringify(response.coverage));
  });
});

describe("resolution under baseUrl follows TypeScript 5's order (ALIAS-1, #1632)", () => {
  const LIB = file("lib/infra/db.ts", "export const other = 1;\n");

  async function targetsWith(specifier: string, paths: object | undefined, ...extra: WireFile[]): Promise<string[]> {
    return targets(await scan(`import "${specifier}";\n`, tsconfig({ compilerOptions: { baseUrl: ".", paths } }), ...extra));
  }

  test("ALIAS-1: paths is tried before baseUrl", async () => {
    const shadow = file("infra/db.ts", "export const shadow = 1;\n");

    assert.deepEqual(await targetsWith("infra/db", { "infra/*": ["lib/infra/*"] }, LIB, shadow), ["file:lib/infra/db.ts"]);
  });

  test("ALIAS-2: baseUrl does not answer for a pattern whose targets are all missing", async () => {
    const response = await scan('import "src/infra/db";\n', tsconfig({ compilerOptions: { baseUrl: ".", paths: { "src/*": ["nowhere/*"] } } }));

    assert.deepEqual(targets(response), ["unresolved:src/infra/db"]);
    assert.equal(response.coverage.complete, false, JSON.stringify(response.coverage));
  });

  test('ALIAS-1: a "*" entry keeps its targets', async () => {
    assert.deepEqual(await targetsWith("infra/db", { "*": ["lib/*"] }, LIB), ["file:lib/infra/db.ts"]);
  });

  test("ALIAS-1: baseUrl and paths declared by different configs", async () => {
    const response = await scan(
      'import "@/db";\n',
      tsconfig({ extends: ["./config/url.json", "./aliases/paths.json"] }),
      tsconfig({ compilerOptions: { baseUrl: "../src" } }, "config/url.json"),
      tsconfig({ compilerOptions: { paths: { "@/*": ["infra/*"] } } }, "aliases/paths.json"),
    );

    assert.deepEqual(targets(response), ["file:src/infra/db.ts"]);
  });

  test("ALIAS-1: a folder under baseUrl wins over a declared package of the same name", async () => {
    const response = await scan('import "infra/db";\n', tsconfig({ compilerOptions: { baseUrl: "src" } }), file("package.json", JSON.stringify({ dependencies: { infra: "1.0.0" } })));

    assert.deepEqual(targets(response), ["file:src/infra/db.ts"]);
  });

  test("ALIAS-2: a declared package stays external where a folder of its name holds no such module", async () => {
    const response = await scan('import "infra/other";\n', tsconfig({ compilerOptions: { baseUrl: "src" } }), file("package.json", JSON.stringify({ dependencies: { infra: "1.0.0" } })));

    assert.deepEqual(targets(response), ["external:infra/other"]);
    assert.equal(response.coverage.complete, true, JSON.stringify(response.coverage));
  });
});

describe("an import coach cannot follow under baseUrl leaves coverage incomplete (ALIAS-2, #1632)", () => {
  function assertIncomplete(response: WireResponse, named: string): void {
    const found = causes(response);
    assert.equal(found.length, 1, JSON.stringify(response.coverage));
    assert.ok(found[0]?.includes(named), found[0]);
    assert.match(found[0] ?? "", /baseUrl/);
    assert.match(found[0] ?? "", /"paths"/);
    assert.equal(response.coverage.complete, false);
  }

  test("ALIAS-2: an alias under baseUrl that names no file is named with the next step", async () => {
    const response = await scan('import "@/infra/gone";\n', tsconfig({ compilerOptions: { baseUrl: "src", paths: { "@/*": ["*"] } } }));

    assertIncomplete(response, "@/infra/gone");
  });

  test("ALIAS-2: a package whose name only starts a file's name under baseUrl stays external", async () => {
    const response = await scan('import "redis";\n', tsconfig({ compilerOptions: { baseUrl: "src" } }), file("src/redis.config.ts", "export {};\n"));

    assert.deepEqual(targets(response).filter((to) => to.includes("redis")), ["external:redis"]);
    assert.equal(response.coverage.complete, true, JSON.stringify(response.coverage));
  });

  test("ALIAS-2: the cause does not claim a correct import is wrong", async () => {
    const response = await scan('import "@/infra/App.vue";\n', tsconfig({ compilerOptions: { baseUrl: "src", paths: { "@/*": ["*"] } } }), file("src/infra/App.vue", "<template/>\n"));

    const [cause] = causes(response);
    assert.match(cause ?? "", /does not read/);
    assert.match(cause ?? "", /no change is needed/);
    assert.equal(response.coverage.complete, false);
  });

  test("ALIAS-2: a baseUrl outside the repository cannot be applied", async () => {
    const response = await scan('import "infra/db";\n', tsconfig({ compilerOptions: { baseUrl: "../elsewhere" } }));

    assertIncomplete(response, "tsconfig.json");
  });

  for (const specifier of ["infra/gone", "@/infra/gone.js", "@/infra/gone.ts", "@/infra/user.service", "@/infra/gone.json.ts"]) {
    test(`ALIAS-2: the missing module ${specifier} leaves coverage incomplete`, async () => {
      assertIncomplete(await scan(`import "${specifier}";\n`, tsconfig({ compilerOptions: { baseUrl: "src", paths: { "@/*": ["*"] } } })), specifier);
    });
  }

  const ASSETS = "css scss sass less styl svg png jpg jpeg gif webp avif ico bmp woff woff2 ttf eot mp3 mp4 webm wav html md txt graphql gql yaml yml json".split(" ");
  test("ALIAS-2: an aliased asset is not source, so it leaves coverage complete", async () => {
    const imports = [...ASSETS.map((extension) => `@/infra/asset.${extension}`), "@/infra/icon.svg?react"];

    const response = await scan(imports.map((specifier) => `import "${specifier}";\n`).join(""), tsconfig({ compilerOptions: { baseUrl: "src", paths: { "@/*": ["*"] } } }));

    assert.deepEqual(causes(response), []);
    assert.equal(response.coverage.complete, true, JSON.stringify(response.coverage));
  });
});
