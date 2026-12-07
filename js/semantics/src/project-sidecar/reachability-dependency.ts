import { builtinModules } from "node:module";

import { VIRTUAL_ROOT, type ProjectSnapshot } from "./vfs.js";

const NODE_BUILTINS: ReadonlySet<string> = new Set(builtinModules);
const DEPENDENCY_FIELDS = ["dependencies", "devDependencies", "peerDependencies", "optionalDependencies"] as const;
const dependencyNamesByManifest = new WeakMap<ProjectSnapshot, Map<string, ReadonlySet<string>>>();

/** A specifier names a package, and not a file, when it is neither relative nor absolute. */
export function isBareSpecifier(specifier: string): boolean {
  return specifier !== "" && !specifier.startsWith(".") && !specifier.startsWith("/");
}

/** The name a package.json lists a specifier under: `@scope/name` for `@scope/name/sub`, and `name` for `name/sub`. */
export function packageNameOf(specifier: string): string {
  const parts = specifier.split("/");
  return specifier.startsWith("@") ? parts.slice(0, 2).join("/") : parts[0];
}

function isNodeBuiltin(specifier: string): boolean {
  return specifier.startsWith("node:") || NODE_BUILTINS.has(specifier);
}

/**
 * Whether a bare specifier is positively a package: a Node built-in, or a package that a package.json governing the
 * importing file lists as a dependency, which is the nearest package.json above it and every one above that, up to the
 * snapshot root. A specifier that is neither could be first-party code behind a path alias that was not resolved, so it is
 * not assumed to be a package.
 */
export function isDependencySpecifier(specifier: string, fromVirtualPath: string, snapshot: ProjectSnapshot): boolean {
  if (!isBareSpecifier(specifier)) return false;
  if (isNodeBuiltin(specifier)) return true;
  const name = packageNameOf(specifier);
  return governingManifestPaths(snapshot.canonicalizeVirtualPath(fromVirtualPath)).some((manifest) => dependencyNames(manifest, snapshot).has(name));
}

function governingManifestPaths(fromVirtualPath: string): string[] {
  const manifests: string[] = [];
  let directory = fromVirtualPath.slice(0, fromVirtualPath.lastIndexOf("/"));
  while (directory.startsWith(VIRTUAL_ROOT)) {
    manifests.push(`${directory}/package.json`);
    if (directory === VIRTUAL_ROOT) break;
    directory = directory.slice(0, directory.lastIndexOf("/"));
  }
  return manifests;
}

function dependencyNames(manifestPath: string, snapshot: ProjectSnapshot): ReadonlySet<string> {
  let cached = dependencyNamesByManifest.get(snapshot);
  if (cached === undefined) {
    cached = new Map();
    dependencyNamesByManifest.set(snapshot, cached);
  }
  let names = cached.get(manifestPath);
  if (names === undefined) {
    names = readDependencyNames(manifestPath, snapshot);
    cached.set(manifestPath, names);
  }
  return names;
}

function readDependencyNames(manifestPath: string, snapshot: ProjectSnapshot): ReadonlySet<string> {
  const text = snapshot.fs.readFile?.(manifestPath);
  if (typeof text !== "string") return new Set();
  try {
    const manifest: unknown = JSON.parse(text);
    if (typeof manifest !== "object" || manifest === null) return new Set();
    const record = manifest as Record<string, unknown>;
    return new Set(DEPENDENCY_FIELDS.flatMap((field) => dependencyKeys(record[field])));
  } catch {
    return new Set();
  }
}

function dependencyKeys(field: unknown): string[] {
  return typeof field === "object" && field !== null && !Array.isArray(field) ? Object.keys(field) : [];
}
