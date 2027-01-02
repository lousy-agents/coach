/**
 * Coach follows imports written through `baseUrl` as TypeScript 5 does (#1632). Each row asks a real TypeScript 5
 * compiler and coach about the same files, so neither side of the comparison is a description of the order.
 */
import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { createRequire } from "node:module";
import { tmpdir } from "node:os";
import { dirname, join, relative } from "node:path";
import { describe, test } from "node:test";

import { file, runSidecar } from "./__tests__/project-sidecar-harness.js";

// TypeScript 5 has an install of its own, as each supported compiler does, so its tsc never shadows the one that builds.
const ts = createRequire(new URL("../compilers/ts-5.9/package.json", import.meta.url))("typescript") as TypeScript5;

interface TypeScript5 {
  sys: { readFile(path: string): string | undefined };
  readConfigFile(path: string, readFile: (path: string) => string | undefined): { config: unknown };
  parseJsonConfigFileContent(config: unknown, host: unknown, basePath: string): { options: unknown };
  resolveModuleName(name: string, containingFile: string, options: unknown, host: unknown): { resolvedModule?: { resolvedFileName: string } };
}

const IMPORTER = "src/domain/a.ts";
const SOURCE = "export const value = 1;\n";

interface Layout {
  options: Record<string, unknown>;
  specifier: string;
  sources: readonly string[];
  installed?: string;
}

/** What TypeScript 5 resolves the specifier to among the project's own files, or undefined for a package or nothing. */
function typescript5Target(root: string, specifier: string): string | undefined {
  const config = ts.readConfigFile(join(root, "tsconfig.json"), ts.sys.readFile);
  const { options } = ts.parseJsonConfigFileContent(config.config, ts.sys, root);
  const resolved = ts.resolveModuleName(specifier, join(root, IMPORTER), options, ts.sys).resolvedModule;
  if (resolved === undefined || resolved.resolvedFileName.includes("/node_modules/")) return undefined;
  return `file:${relative(root, resolved.resolvedFileName)}`;
}

async function bothTargets(layout: Layout): Promise<{ typescript5: string | undefined; coach: string }> {
  const manifest = layout.installed ? { dependencies: { [layout.installed]: "1.0.0" } } : {};
  const committed: Record<string, string> = {
    "tsconfig.json": JSON.stringify({ compilerOptions: { module: "commonjs", ...layout.options }, files: [IMPORTER] }),
    "package.json": JSON.stringify(manifest),
    [IMPORTER]: `import "${layout.specifier}";\n`,
    ...Object.fromEntries(layout.sources.map((path) => [path, SOURCE])),
  };
  const installed: Record<string, string> = layout.installed
    ? { [`node_modules/${layout.installed}/package.json`]: '{"types":"index.d.ts"}', [`node_modules/${layout.installed}/index.d.ts`]: SOURCE }
    : {};
  const root = mkdtempSync(join(tmpdir(), "coach-ts5-"));
  try {
    for (const [path, content] of Object.entries({ ...committed, ...installed })) {
      mkdirSync(dirname(join(root, path)), { recursive: true });
      writeFileSync(join(root, path), content);
    }
    const { response } = await runSidecar({ files: Object.entries(committed).map(([path, content]) => file(path, content)) });
    const edges = response.import_edges ?? [];
    assert.equal(edges.length, 1, JSON.stringify(response));
    return { typescript5: typescript5Target(root, layout.specifier), coach: edges[0]?.to ?? "" };
  } finally {
    rmSync(root, { recursive: true, force: true });
  }
}

const LAYOUTS: Readonly<Record<string, Layout>> = {
  "baseUrl alone": { options: { baseUrl: "src" }, specifier: "infra/db", sources: ["src/infra/db.ts"] },
  "a matching paths pattern": { options: { baseUrl: "src", paths: { "@/*": ["*"] } }, specifier: "@/infra/db", sources: ["src/infra/db.ts"] },
  "a ./ target under baseUrl": { options: { baseUrl: "src", paths: { "@/*": ["./infra/*"] } }, specifier: "@/db", sources: ["src/infra/db.ts"] },
  "a specifier no pattern matches": { options: { baseUrl: "src", paths: { "@/*": ["*"] } }, specifier: "infra/db", sources: ["src/infra/db.ts"] },
  "a pattern that misses where baseUrl holds the name": { options: { baseUrl: ".", paths: { "src/*": ["nowhere/*"] } }, specifier: "src/infra/db", sources: ["src/infra/db.ts"] },
  "an exact pattern that misses": { options: { baseUrl: "src", paths: { app: ["nope"] } }, specifier: "app", sources: ["src/app.ts"] },
  'a "*" entry that hits': { options: { baseUrl: ".", paths: { "*": ["lib/*"] } }, specifier: "infra/db", sources: ["lib/infra/db.ts", "infra/db.ts"] },
  'a "*" entry that misses': { options: { baseUrl: ".", paths: { "*": ["lib/*"] } }, specifier: "src/infra/db", sources: ["src/infra/db.ts"] },
  'a "*" entry that misses for an installed package with a folder of its name': {
    options: { baseUrl: "src", paths: { "*": ["types/*"] } },
    specifier: "express",
    sources: ["src/express/index.ts"],
    installed: "express",
  },
  "a folder of an installed package's name": { options: { baseUrl: "src" }, specifier: "express", sources: ["src/express/index.ts"], installed: "express" },
  "a file whose name only starts with a package's name": { options: { baseUrl: "src" }, specifier: "redis", sources: ["src/redis.config.ts"] },
};

describe("coach resolves imports under baseUrl to the file TypeScript 5 does (ALIAS-1, #1632)", () => {
  for (const [layout, fixture] of Object.entries(LAYOUTS)) {
    test(`ALIAS-1: ${layout}`, async () => {
      const { typescript5, coach } = await bothTargets(fixture);

      assert.equal(coach.startsWith("file:") ? coach : undefined, typescript5, `coach: ${coach}`);
    });
  }
});
