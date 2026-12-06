import type { FileSystem } from "typescript/unstable/fs";

import { declaredDependencyNames } from "./established-packages.js";
import type { ProjectFile } from "./protocol.js";
import { isRecord, mirrorInSnapshotPackages, tryParseJson, type PackageJsonInfo } from "./vfs-package-mirror.js";
import { basename, dirnameRepo, fromVirtualPath, toVirtualPath } from "./vfs-paths.js";

export { isRecord, type PackageJsonInfo };
export { fromVirtualPath, toVirtualPath, VIRTUAL_ROOT } from "./vfs-paths.js";

type CreateVirtualFileSystem = typeof import("typescript/unstable/fs").createVirtualFileSystem;

export interface ProjectSnapshot {
  fs: FileSystem;
  nonMirrorVirtualPaths: ReadonlySet<string>;
  packagesByName: ReadonlyMap<string, PackageJsonInfo>;
  /** The package names each package.json declares as dependencies of any kind, by the repo directory it sits in ("" for the root). */
  declaredDependencies: ReadonlyMap<string, ReadonlySet<string>>;
  unmirror(virtualPath: string): string;
  /**
   * Rewrites a virtual path (mirror or original, any casing) to the
   * exact-cased original snapshot virtual path when one exists. On
   * case-insensitive hosts, TS's checker lowercases declaration paths;
   * stable `file:` IDs must still match the request inventory byte-for-byte.
   */
  canonicalizeVirtualPath(virtualPath: string): string;
  toRepoPath(virtualPath: string): string | undefined;
}

export function buildProjectSnapshot(
  files: readonly ProjectFile[],
  createVirtualFileSystem: CreateVirtualFileSystem,
  listingPaths: readonly string[] = [],
): ProjectSnapshot {
  const inventory = indexSnapshotFiles(files);
  const packages = mirrorInSnapshotPackages(files, inventory.contentByPath);
  const record = { ...listingStubs(listingPaths), ...inventory.record, ...packages.mirrorRecord };

  return {
    fs: confinedFileSystem(record, createVirtualFileSystem),
    nonMirrorVirtualPaths: inventory.nonMirrorVirtualPaths,
    packagesByName: packages.packagesByName,
    declaredDependencies: declaredDependenciesByDirectory(files, inventory.contentByPath),
    ...pathCanonicalizers(inventory.originalByLower, packages.mirrorToOriginal, packages.mirrorByLower),
  };
}

function declaredDependenciesByDirectory(
  files: readonly ProjectFile[],
  contentByPath: ReadonlyMap<string, string>,
): Map<string, Set<string>> {
  const byDirectory = new Map<string, Set<string>>();
  for (const f of files) {
    if (basename(f.path) !== "package.json" || f.path.split("/").includes("node_modules")) continue;
    const parsed = tryParseJson(contentByPath.get(f.path) ?? "");
    if (isRecord(parsed)) byDirectory.set(dirnameRepo(f.path), declaredDependencyNames(parsed));
  }
  return byDirectory;
}

/**
 * An empty file for each path the request only names. It lets a tsconfig's include list the file, and nothing else: it
 * is in neither the inventory nor the packages, so resolution sees what it saw before the file was named.
 */
function listingStubs(listingPaths: readonly string[]): Record<string, string> {
  const stubs: Record<string, string> = {};
  for (const path of listingPaths) stubs[toVirtualPath(path)] = "";
  return stubs;
}

interface SnapshotInventory {
  record: Record<string, string>;
  nonMirrorVirtualPaths: Set<string>;
  contentByPath: Map<string, string>;
  originalByLower: Map<string, string>;
}

function indexSnapshotFiles(files: readonly ProjectFile[]): SnapshotInventory {
  const record: Record<string, string> = {};
  const nonMirrorVirtualPaths = new Set<string>();
  const contentByPath = new Map<string, string>();
  const originalByLower = new Map<string, string>();

  for (const f of files) {
    const content = Buffer.from(f.content_b64, "base64").toString("utf8");
    const vpath = toVirtualPath(f.path);
    record[vpath] = content;
    nonMirrorVirtualPaths.add(vpath);
    originalByLower.set(vpath.toLowerCase(), vpath);
    contentByPath.set(f.path, content);
  }

  return { record, nonMirrorVirtualPaths, contentByPath, originalByLower };
}

// Confines snapshot content reads and directory listings. fileExists is
// not overridden: createVirtualFileSystem already returns boolean false
// for paths outside the snapshot, and tsgo's native server still host-
// stats for compiler-package lookups. Wrapping fileExists does not
// demonstrate AC-RUN-3.
function confinedFileSystem(record: Record<string, string>, createVirtualFileSystem: CreateVirtualFileSystem): FileSystem {
  const base = createVirtualFileSystem(record);
  return {
    ...base,
    readFile: (fileName) => {
      const result = base.readFile ? base.readFile(fileName) : undefined;
      // Explicit null (not undefined) on a miss — undefined falls through
      // to the real filesystem and breaks snapshot confinement.
      return result === undefined ? null : result;
    },
    getAccessibleEntries: (directoryName) => {
      const result = base.getAccessibleEntries ? base.getAccessibleEntries(directoryName) : undefined;
      return result === undefined ? { files: [], directories: [] } : result;
    },
  };
}

function pathCanonicalizers(
  originalByLower: ReadonlyMap<string, string>,
  mirrorToOriginal: ReadonlyMap<string, string>,
  mirrorByLower: ReadonlyMap<string, string>,
): Pick<ProjectSnapshot, "unmirror" | "canonicalizeVirtualPath" | "toRepoPath"> {
  const unmirror = (virtualPath: string): string => {
    return mirrorToOriginal.get(virtualPath) ?? mirrorByLower.get(virtualPath.toLowerCase()) ?? virtualPath;
  };

  const canonicalizeVirtualPath = (virtualPath: string): string => {
    const unmirrored = unmirror(virtualPath);
    return originalByLower.get(unmirrored.toLowerCase()) ?? unmirrored;
  };

  const toRepoPath = (virtualPath: string): string | undefined => {
    return fromVirtualPath(canonicalizeVirtualPath(virtualPath));
  };

  return { unmirror, canonicalizeVirtualPath, toRepoPath };
}
