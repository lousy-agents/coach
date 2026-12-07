/**
 * The route registrations the search entered (#1230): a registration counts when every handler it names was entered and the
 * walk of none of them met a gap other than the depth bound. The count is the sidecar's own, so a report can say how many
 * registrations an all-clear is about.
 */
import assert from "node:assert/strict";
import { describe, test } from "node:test";

import { file, runSidecar } from "./__tests__/project-sidecar-harness.js";

const APP = [
  "interface App {",
  "  get(path: string, ...handlers: Array<(req: unknown, res: unknown) => void>): void;",
  "}",
  "declare const app: App;",
  "",
].join("\n");
const OK = "export function ok(req: unknown, res: unknown): void {\n  console.log(req, res);\n}\n";
const LAZY = "export async function lazy(req: unknown, res: unknown): Promise<void> {\n  const m = await import(\"./other\");\n  console.log(await m.other(), req, res);\n}\n";
const UNENTERED = "declare const unentered: { run(req: unknown, res: unknown): void };\n";
const OTHER = "export async function other(): Promise<number> {\n  return 1;\n}\n";
/** A route file of its own with the clean handler, because an import() anywhere in a registering file, as LAZY holds, makes
 * every handler registered there one whose search met a gap (#1255). */
const CLEAN_ROUTES = (registrations: string): ReturnType<typeof file> => file("src/clean-routes.ts", APP + OK + registrations);
const HELPER_CALLER = "export function viaHelper(req: unknown, res: unknown): void {\n  helper(req, res);\n}\nfunction helper(req: unknown, res: unknown): void {\n  console.log(req, res);\n}\n";

async function routeCounts(source: string, extra: Array<ReturnType<typeof file>> = []): Promise<{ registrations?: number; searched?: number }> {
  const { response, exitCode } = await runSidecar({
    files: [
      file("tsconfig.json", JSON.stringify({ compilerOptions: { module: "esnext", moduleResolution: "bundler", target: "es2022" } })),
      file("src/routes.ts", source),
      file("src/other.ts", OTHER),
      ...extra,
    ],
  });
  assert.equal(exitCode, 0, JSON.stringify(response));
  assert.equal(response.error, undefined, JSON.stringify(response));
  const counts = response.coverage.counts;
  return { registrations: counts?.route_registrations, searched: counts?.route_registrations_searched };
}

async function searchedCount(source: string, extra: Array<ReturnType<typeof file>> = []): Promise<number | undefined> {
  return (await routeCounts(source, extra)).searched;
}

describe("route_registrations_searched (#1230)", () => {
  test("is the number of registrations whose handlers were all entered", async () => {
    assert.equal(await searchedCount(APP + OK + 'app.get("/a", ok);\napp.get("/b", ok);\napp.get("/c", ok);\n'), 3);
  });

  test("is absent when the project has no route registration", async () => {
    assert.equal(await searchedCount(OK), undefined);
  });

  test("counts a registration whose handler is an inline function, as it counts one beside it", async () => {
    assert.equal(await searchedCount(APP + OK + 'app.get("/a", ok);\napp.get("/b", (req, res) => { console.log(req, res); });\n'), 2);
  });

  test("leaves out a registration whose handler is a member access, and counts the one beside it", async () => {
    assert.equal(await searchedCount(APP + OK + UNENTERED + 'app.get("/a", ok);\napp.get("/b", unentered.run);\n'), 1);
  });

  for (const [form, handler, extra] of [
    ["an inline arrow function", "(req: unknown, res: unknown) => { console.log(req, res); }", ""],
    ["an inline function expression", "function (req: unknown, res: unknown) { console.log(req, res); }", ""],
    ["a function bound to a const", "boundArrow", "const boundArrow = (req: unknown, res: unknown): void => { console.log(req, res); };\n"],
    ["a function expression bound to a const", "boundExpr", "const boundExpr = function (req: unknown, res: unknown): void { console.log(req, res); };\n"],
  ] as const) {
    test(`${form} as the handler is entered, so it is in the total and in the searched, alone and beside a followed registration`, async () => {
      const registration = `${extra}app.get("/a", ${handler});\n`;

      assert.deepEqual(await routeCounts(APP + registration), { registrations: 1, searched: 1 });
      assert.deepEqual(await routeCounts(APP + OK + 'app.get("/ok", ok);\n' + registration), { registrations: 2, searched: 2 });
    });
  }

  test("a function bound to a const in another file and imported is entered, so it is in the total and in the searched", async () => {
    const extra = [file("src/bound.ts", "export const imported = (req: unknown, res: unknown): void => { console.log(req, res); };\n")];
    const importLine = 'import { imported } from "./bound";\n';

    assert.deepEqual(await routeCounts(importLine + APP + 'app.get("/a", imported);\n', extra), { registrations: 1, searched: 1 });
    assert.deepEqual(await routeCounts(importLine + APP + OK + 'app.get("/ok", ok);\napp.get("/a", imported);\n', extra), { registrations: 2, searched: 2 });
  });

  test("leaves out a registration that names an entered handler and one that was not entered", async () => {
    assert.equal(await searchedCount(APP + OK + UNENTERED + 'app.get("/a", ok, unentered.run);\n'), undefined);
  });

  test("counts each registration of a handler that more than one registration names", async () => {
    assert.equal(await searchedCount(APP + OK + 'app.get("/a", ok);\napp.get("/b", ok);\n'), 2);
  });

  test("counts a registration whose handler calls a function the walk does not follow, which is the depth bound", async () => {
    assert.equal(await searchedCount(APP + HELPER_CALLER + 'app.get("/a", viaHelper);\n'), 1);
  });

  test("leaves out a registration whose handler calls through a dynamic import", async () => {
    assert.equal(await searchedCount(APP + LAZY + 'app.get("/a", lazy);\n'), undefined);
  });

  test("leaves out every registration of a handler whose walk met such a gap, not only the first", async () => {
    assert.equal(await searchedCount(APP + LAZY + 'app.get("/a", lazy);\napp.get("/b", lazy);\n', [CLEAN_ROUTES('app.get("/c", ok);\n')]), 1);
  });

  test("adds up the registrations of every project", async () => {
    const counts = await routeCounts(APP + OK + 'app.get("/a", ok);\n', [
      file("second/tsconfig.json", JSON.stringify({ compilerOptions: { module: "esnext", moduleResolution: "bundler", target: "es2022" } })),
      file("second/routes.ts", APP + OK + 'app.get("/b", ok);\napp.get("/c", ok);\n'),
    ]);
    assert.deepEqual(counts, { registrations: 3, searched: 3 });
  });

  test("leaves out a registration whose options name no handler at all", async () => {
    const options = [
      "interface Fastify {",
      "  get(path: string, options: { handler: (req: unknown, res: unknown) => void }): void;",
      "}",
      "declare const fastify: Fastify;",
      "// @ts-expect-error the options name no handler",
      'fastify.get("/a", {});',
      "",
    ].join("\n");
    assert.equal(await searchedCount(options), undefined);
  });

  test("leaves out a registration of a handler another project walked and met a gap in", async () => {
    const compilerOptions = { module: "esnext", moduleResolution: "bundler", target: "es2022" };
    const { response, exitCode } = await runSidecar({
      files: [
        file("a/tsconfig.json", JSON.stringify({ compilerOptions, include: ["../src/a.ts"] })),
        file("src/a.ts", APP + LAZY + 'app.get("/a", lazy);\n'),
        file("src/other.ts", OTHER),
        file("b/tsconfig.json", JSON.stringify({ compilerOptions, include: ["b.ts"] })),
        file("b/b.ts", 'import { lazy } from "../src/a";\n' + APP.replace("declare const app", "declare const second") + 'second.get("/b", lazy);\n'),
      ],
    });
    assert.equal(exitCode, 0, JSON.stringify(response));
    assert.equal(response.coverage.counts?.route_registrations_searched, undefined, JSON.stringify(response.coverage));
  });

  test("leaves out a registration of a handler another project's walk met such a gap in", async () => {
    const count = await searchedCount(APP + LAZY + 'app.get("/a", lazy);\n', [
      file("second/tsconfig.json", JSON.stringify({ compilerOptions: { module: "esnext", moduleResolution: "bundler", target: "es2022" }, include: ["../src/routes.ts"] })),
    ]);
    assert.equal(count, undefined);
  });

  test("route_registrations counts every registration met, searched or not, beside the ones searched", async () => {
    assert.deepEqual(await routeCounts(APP + LAZY + 'app.get("/b", lazy);\n', [CLEAN_ROUTES('app.get("/a", ok);\napp.get("/c", ok);\n')]), { registrations: 3, searched: 2 });
  });

  test("route_registrations is absent when there is no registration", async () => {
    assert.deepEqual(await routeCounts(OK), { registrations: undefined, searched: undefined });
  });

  test("a registration whose receiver the compiler cannot say has the method is in the total, and not in the searched", async () => {
    const source = APP + OK + 'declare const maybe: App | undefined;\napp.get("/a", ok);\nmaybe?.get("/b", ok);\n';

    assert.deepEqual(await routeCounts(source), { registrations: 2, searched: 1 });
  });

  test("a route-shaped call on a receiver typed any is in the total", async () => {
    assert.deepEqual(await routeCounts(OK + 'declare const loose: any;\nloose.get("/a", ok);\n'), { registrations: 1, searched: undefined });
  });

  test("a route-shaped call whose path does not start with a slash is in the total, as on main", async () => {
    assert.deepEqual(await routeCounts(APP + OK + 'app.get("users", ok);\ndeclare const loose: any;\nloose.get("key", ok);\n'), { registrations: 2, searched: 1 });
  });

  for (const [clause, call] of [
    ["its first argument is not a string or template literal", 'loose.get(5, ok);'],
    ["its method is not a registration method", 'loose.fetch("/a", ok);'],
    ["it has no second argument", 'loose.get("/a");'],
  ] as const) {
    test(`a call on a receiver typed any is in no count when ${clause}`, async () => {
      assert.deepEqual(await routeCounts(OK + `declare const loose: any;\n${call}\n`), { registrations: undefined, searched: undefined });
    });
  }

  for (const [shape, call] of [
    ["a use call with a string path", 'app.use("/x", ok);'],
    ["a use call with a template path", "app.use(`/x`, ok);"],
    ["an element-access call of a registration method", 'app["get"]("/x", ok);'],
    ["a route chain", 'app.route("/x").get(ok);'],
    ["a route chain of several methods, which counts once", 'app.route("/x").get(ok).get(ok);'],
    ["a use call whose first argument is not a string or template literal but which hands a function", "app.use(5, ok);"],
  ] as const) {
    const source = `interface App {\n  use(path: string, handler: () => void): void;\n  route(path: string): { get(handler: () => void): { get(handler: () => void): void } };\n  get(path: string, handler: () => void): void;\n}\ndeclare const app: App;\n${OK}`;

    test(`${shape} is in the total only, and alone leaves no count to read an all-clear from`, async () => {
      assert.deepEqual(await routeCounts(`${source}${call}\n`), { registrations: 1, searched: undefined });
    });

    test(`${shape} beside a followed registration keeps the total above the searched`, async () => {
      assert.deepEqual(await routeCounts(`${source}app.get("/ok", ok);\n${call}\n`), { registrations: 2, searched: 1 });
    });
  }

  for (const [clause, call] of [
    ["a use call with no handler", 'app.use("/x");'],
    ["an element-access call of a method that is not a registration method", 'app["fetch"]("/x", ok);'],
    ["an element-access call whose method is not a literal", 'app[name]("/x", ok);'],
    ["a route call that no registration method follows", 'app.route("/x");'],
  ] as const) {
    test(`${clause} is in no count`, async () => {
      const source = `interface App {\n  use(path: string, handler: () => void): void;\n  route(path: string): unknown;\n}\ndeclare const app: App;\ndeclare const name: string;\n${OK}`;

      assert.deepEqual(await routeCounts(`${source}${call}\n`), { registrations: undefined, searched: undefined });
    });
  }

  test("an array literal of handlers is read by its elements, and counts as one searched registration", async () => {
    assert.deepEqual(await routeCounts(APP + OK + 'app.get("/a", [ok, ok]);\n'), { registrations: 1, searched: 1 });
  });

  test("an array literal with no handler in it is a registration with nothing searched", async () => {
    assert.deepEqual(await routeCounts(APP + OK + 'app.get("/a", []);\n'), { registrations: 1, searched: undefined });
  });

  for (const [clause, call] of [
    ["an element-access call with no handler", 'app["get"]("/x");'],
    ["an element-access call whose first argument is not a string or template literal", 'app["get"](5, ok);'],
    ["a route chain whose route call has no path", "app.route().get(ok);"],
    ["a route chain whose route call has a path that is not a string or template literal", "app.route(5).get(ok);"],
    ["a route chain whose method is not a registration method", 'app.route("/x").foo(ok);'],
    ["a chain on a call that is not route", 'app.other("/x").get(ok);'],
  ] as const) {
    test(`${clause} is in no count`, async () => {
      const source = `interface App {\n  route(path?: unknown): { get(handler: () => void): void; foo(handler: () => void): void };\n  other(path: string): { get(handler: () => void): void };\n  get(path: string, handler?: () => void): void;\n}\ndeclare const app: App;\n${OK}`;

      assert.deepEqual(await routeCounts(`${source}${call}\n`), { registrations: undefined, searched: undefined });
    });
  }

  test("a registration method called with a constant path is searched, because the path is read (#1192)", async () => {
    const source = `${APP}${OK}const routePath = "/x";\n`;

    assert.deepEqual(await routeCounts(`${source}app.get(routePath, ok);\n`), { registrations: 1, searched: 1 });
    assert.deepEqual(await routeCounts(`${source}app.get("/ok", ok);\napp.get(routePath, ok);\n`), { registrations: 2, searched: 2 });
  });

  test("a registration method called with a path held in a string parameter is in the total", async () => {
    assert.deepEqual(await routeCounts(`${APP}${OK}export function register(path: string): void {\n  app.get(path, ok);\n}\n`), { registrations: 1, searched: undefined });
  });

  test("a registration method called with a string expression as its path is in the total only", async () => {
    const source = `${APP}${OK}declare const suffix: string;\n`;

    assert.deepEqual(await routeCounts(`${source}app.get(suffix + "/x", ok);\n`), { registrations: 1, searched: undefined });
  });

  for (const [clause, call] of [
    ["a first argument that is an object, as in lodash's get(object, path)", 'declare const object: { a: number };\ndeclare function get(o: unknown, p: unknown): void;\nobj.get(object, ok);'],
    ["a first argument whose type is not a string", "declare const count: number;\nobj.get(count, ok);"],
    ["a method that is not a registration method", 'declare const routePath: string;\nobj.fetch(routePath, ok);'],
    ["no second argument", 'declare const routePath: string;\nobj.get(routePath);'],
  ] as const) {
    test(`a name as the path is in no count with ${clause}`, async () => {
      const source = `declare const obj: { get(a: unknown, b?: unknown): void; fetch(a: unknown, b?: unknown): void };\n${OK}`;

      assert.deepEqual(await routeCounts(`${source}${call}\n`), { registrations: undefined, searched: undefined });
    });
  }
});

async function handlerGaps(source: string, extra: Array<ReturnType<typeof file>> = []): Promise<string[]> {
  const { response } = await runSidecar({
    files: [
      ...extra,
      file("tsconfig.json", JSON.stringify({ compilerOptions: { module: "esnext", moduleResolution: "bundler", target: "es2022" } })),
      file("src/routes.ts", source),
    ],
  });
  return (response.coverage.diagnostics ?? []).filter((d) => d.code === "ts_reachability_unresolved_handler_gap").map((d) => d.message);
}

describe("a registration whose handlers the search does not enter records the handler gap", () => {
  const ROUTER = [
    "interface Router { use(path: string, handler: () => void): void; route(path: string): { get(handler: () => void): void }; get(path: string, handler?: () => void): void }",
    "declare const app: Router;",
    "declare const routePath: string;",
    "",
  ].join("\n");

  for (const [shape, call] of [
    ["a use call that hands a function to a path", 'app.use("/x", () => undefined);'],
    ["an element-access registration", 'app["get"]("/x", () => undefined);'],
    ["a route chain", 'app.route("/x").get(() => undefined);'],
    ["a path held in a name", "app.get(routePath, () => undefined);"],
  ] as const) {
    test(`${shape} is a gap`, async () => {
      const gaps = await handlerGaps(`${ROUTER}${call}\n`);

      assert.equal(gaps.length, 1, JSON.stringify(gaps));
    });
  }

  test("a use call that hands only a router object, as in app.use('/api', router), is not a gap", async () => {
    assert.deepEqual(await handlerGaps(`${ROUTER}declare const router: object;\napp.use("/api", router as never);\n`), []);
  });

  test("a registration whose handler is entered is not a gap", async () => {
    assert.deepEqual(await handlerGaps(`${ROUTER}function ok(): void {}\napp.get("/x", ok);\n`), []);
  });

  test("a route-shaped call on a receiver the compiler cannot say has the method is a gap, with the type unresolved", async () => {
    const gaps = await handlerGaps(`declare const loose: any;\nloose.get("/x", () => undefined);\n`);

    assert.equal(gaps.length, 1, JSON.stringify(gaps));
  });

  test("a registration that hands the framework no handler is no gap, however its path is written (#1265 B1)", async () => {
    const clients = "declare const client: { get(url: string, options?: unknown): void; post(url: string, body: unknown): void };\ndeclare const loose: any;\ndeclare const url: string;\ndeclare const body: object;\n";

    for (const call of [
      'client.get(routePath + "/x", { headers: {} });',
      "client.get(url, { headers: {} });",
      "client.post(url, body);",
      'loose.get("/x", 1);',
      'loose.get("/x", { headers: {} });',
      'loose.get("/x", { handler: 1 });',
    ]) {
      assert.deepEqual(await handlerGaps(`${ROUTER}${clients}${call}\n`), [], call);
    }
  });

  test("an argument typed any is not a handler on its own, a known limit", async () => {
    assert.deepEqual(await handlerGaps(`declare const loose: any;\ndeclare const unresolved: any;\nloose.get("/x", unresolved);\n`), []);
  });

  test("each form of handler gaps on a receiver the compiler cannot trace (#1265 B1)", async () => {
    const declarations = "declare const loose: any;\nfunction h(): void {}\nconst bound = (): void => undefined;\nfunction make(): () => void {\n  return h;\n}\nconst handler = h;\n";

    for (const call of [
      'loose.get("/x", () => undefined);',
      'loose.get("/x", function () {});',
      'loose.get("/x", h);',
      'loose.get("/x", bound);',
      'loose.get("/x", make());',
      'loose.get("/x", { handler: h });',
      'loose.get("/x", { handler: () => undefined });',
      'loose.get("/x", { handler() {} });',
      'loose.get("/x", { handler });',
    ]) {
      assert.equal((await handlerGaps(`${declarations}${call}\n`)).length, 1, call);
    }
  });

  test("a route call that takes an options object holding a handler is a gap, and one with no handler in it is not", async () => {
    const source = "declare const server: { route(options: { method: string; url: string; handler?: () => void }): void };\n";

    assert.equal((await handlerGaps(`${source}server.route({ method: "GET", url: "/x", handler: () => undefined });\n`)).length, 1);
    assert.deepEqual(await handlerGaps(`${source}server.route({ method: "GET", url: "/x" });\n`), []);
  });

  const USE = "interface Use { use(...handlers: unknown[]): void }\ndeclare const app: Use;\n";

  test("a use call handed a call to a function declared in the project is a gap", async () => {
    const gaps = await handlerGaps(`${USE}function makeAuth(): () => void {\n  return () => undefined;\n}\napp.use(makeAuth());\n`);

    assert.equal(gaps.length, 1, JSON.stringify(gaps));
  });

  test("a use call handed a call to a declared dependency is not a gap, and one to an undeclared package is", async () => {
    const source = `import cors from "cors";\n${USE}app.use(cors());\n`;

    assert.deepEqual(await handlerGaps(source, [file("package.json", JSON.stringify({ dependencies: { cors: "^2" } }))]), []);
    assert.equal((await handlerGaps(source, [file("package.json", JSON.stringify({ dependencies: {} }))])).length, 1);
  });

  test("a use call handed a call to a Node built-in is not a gap", async () => {
    assert.deepEqual(await handlerGaps(`import { createRequire } from "node:module";\n${USE}app.use(createRequire("/"));\n`), []);
  });
});
