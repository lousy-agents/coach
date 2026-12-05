import assert from "node:assert/strict";
import { describe, test } from "node:test";

import { declaredDependencyNames, isEstablishedPackage, packageNameOf } from "../dist/project-sidecar/established-packages.js";

const declared = (byDir: Record<string, string[]>): Map<string, Set<string>> =>
  new Map(Object.entries(byDir).map(([dir, names]) => [dir, new Set(names)]));

describe("packageNameOf", () => {
  for (const [specifier, name] of [
    ["left-pad", "left-pad"],
    ["left-pad/lib/x", "left-pad"],
    ["@acme/util", "@acme/util"],
    ["@acme/util/lib/x", "@acme/util"],
  ] as const) {
    test(`${specifier} names ${name}`, () => assert.equal(packageNameOf(specifier), name));
  }
});

describe("declaredDependencyNames", () => {
  test("reads the four dependency tables and maps a @types package to the package it types", () => {
    const names = declaredDependencyNames({
      dependencies: { a: "1" },
      devDependencies: { b: "1", "@types/c": "1", "@types/acme__d": "1" },
      peerDependencies: { e: "1" },
      optionalDependencies: { f: "1" },
      scripts: { g: "x" },
    });

    assert.deepEqual([...names].sort(), ["@acme/d", "@types/acme__d", "@types/c", "a", "b", "c", "e", "f"]);
  });

  test("ignores a dependency table that is not an object", () => {
    assert.deepEqual([...declaredDependencyNames({ dependencies: ["a"], devDependencies: "b" })], []);
  });
});

describe("isEstablishedPackage", () => {
  const none = declared({});

  test("a relative or rooted specifier establishes nothing, even when a package of that name is declared", () => {
    const names = declared({ "": ["x"] });
    for (const specifier of ["./x", "../x", ".", "..", "/x"]) assert.equal(isEstablishedPackage(specifier, "src/a.ts", names), false, specifier);
  });

  test("a declaration in the importing file's own directory, an ancestor, or the root counts; a sibling's or a descendant's does not", () => {
    const names = declared({ "src/api": ["own"], src: ["mid"], "": ["top"], "src/other": ["sibling"], "src/api/deep": ["below"] });
    for (const [specifier, expected] of [["own", true], ["mid", true], ["top", true], ["sibling", false], ["below", false]] as const) {
      assert.equal(isEstablishedPackage(specifier, "src/api/a.ts", names), expected, specifier);
    }
  });

  test("a bare built-in name is established, and the same name with an unlisted subpath is not", () => {
    assert.equal(isEstablishedPackage("fs", "a.ts", none), true);
    assert.equal(isEstablishedPackage("fs/promises", "a.ts", none), true);
    assert.equal(isEstablishedPackage("fs/other", "a.ts", none), false);
    assert.equal(isEstablishedPackage("test", "a.ts", none), false);
  });

  test("a node: or bun: prefix is established whatever follows it; jsr: and npm: are not", () => {
    assert.equal(isEstablishedPackage("node:anything", "a.ts", none), true);
    assert.equal(isEstablishedPackage("bun:anything", "a.ts", none), true);
    assert.equal(isEstablishedPackage("jsr:@std/path", "a.ts", none), false);
    assert.equal(isEstablishedPackage("npm:left-pad", "a.ts", none), false);
  });
});
