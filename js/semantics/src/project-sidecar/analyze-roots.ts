import type { Project } from "typescript/unstable/sync";

import { isWithinRoot, normalizeRoot } from "./discover.js";
import type { ProjectFile, RootScopeFact } from "./protocol.js";
import { isTypeScriptSourcePath } from "./source-extensions.js";
import { testHookDropRoot } from "./test-hook.js";
import { fromVirtualPath, toVirtualPath, type ProjectSnapshot } from "./vfs.js";

export function computeRootScopes(
  roots: readonly string[] | undefined,
  projects: readonly Project[],
  snapshot: ProjectSnapshot,
  visited: ReadonlySet<string>,
  files: readonly ProjectFile[],
  relativeJavaScriptImports: () => ReadonlyMap<string, readonly string[]> = () => new Map(),
): RootScopeFact[] | undefined {
  if (!roots || roots.length === 0) return undefined;
  const relativeJavaScript = relativeJavaScriptImports();
  const normalizedRoots = [...new Set(roots.map(normalizeRoot))].sort();
  const dropRoot = testHookDropRoot !== undefined ? normalizeRoot(testHookDropRoot) : undefined;
  const listed = listedByAnyProject(projects, snapshot);
  const unlisted = unlistedSources(listed, snapshot, files);
  const listedPaths = [...listed].map((path) => fromVirtualPath(path)).filter((path): path is string => path !== undefined);
  const listedJavaScript = listedPaths.filter(isJavaScriptFamily).sort();
  const importedJavaScript = importedJavaScriptFiles(projects, snapshot, listed, [...relativeJavaScript.keys()]);
  const importers = importersOf(importedJavaScript, relativeJavaScript);
  return normalizedRoots
    .filter((root) => root !== dropRoot)
    .map((root) => rootScopeFor(root, projects, snapshot, visited, unlisted, listedPaths, listedJavaScript, importedJavaScript, importers));
}

/** The files the opened projects list (rootFiles), wherever each project's tsconfig is, with how many projects list each. */
function listingCounts(projects: readonly Project[], snapshot: ProjectSnapshot): Map<string, number> {
  const counts = new Map<string, number>();
  for (const project of projects) {
    const own = new Set([...project.rootFiles].map((virtualPath) => snapshot.canonicalizeVirtualPath(virtualPath)));
    for (const path of own) counts.set(path, (counts.get(path) ?? 0) + 1);
  }
  return counts;
}

function listedByAnyProject(projects: readonly Project[], snapshot: ProjectSnapshot): Set<string> {
  return new Set(listingCounts(projects, snapshot).keys());
}

/** How many files more than one opened project lists. Such a file is analysed once, by the first project in sorted order. */
export function countFilesListedByMultipleProjects(projects: readonly Project[], snapshot: ProjectSnapshot): number {
  return [...listingCounts(projects, snapshot).values()].filter((count) => count > 1).length;
}

/**
 * The TypeScript sources no opened project lists. A project lists the files its own include reaches (rootFiles), and a
 * file it only imports is analysed with it but not listed, so it is unlisted here. A source under a dot-prefixed
 * directory is left out, as the compiler's default include leaves it out.
 */
function unlistedSources(listed: ReadonlySet<string>, snapshot: ProjectSnapshot, files: readonly ProjectFile[]): string[] {
  return files
    .map((file) => file.path)
    .filter((path) => isDefaultIncluded(path) && !listed.has(snapshot.canonicalizeVirtualPath(toVirtualPath(path))))
    .sort();
}

/**
 * The first-party JavaScript the opened programs hold that no project lists: files an import reached, with allowJs on. It names
 * paths only and reads no file. A specifier such as ./foo.js that resolves to foo.ts never appears, because the program holds
 * foo.ts, and a file the program holds from node_modules is left out.
 */
function importedJavaScriptInPrograms(projects: readonly Project[], snapshot: ProjectSnapshot, listed: ReadonlySet<string>): string[] {
  const imported = new Set<string>();
  for (const project of projects) {
    for (const virtualPath of project.program.getSourceFileNames()) {
      const canonical = snapshot.canonicalizeVirtualPath(virtualPath);
      const repoPath = fromVirtualPath(canonical);
      if (repoPath === undefined || !isJavaScriptFamily(repoPath) || isUnderNodeModules(repoPath) || listed.has(canonical)) continue;
      imported.add(repoPath);
    }
  }
  return [...imported].sort();
}

/** The program's JavaScript and the JavaScript a relative import reaches on disk, each file once, and never one a project lists. */
function importedJavaScriptFiles(
  projects: readonly Project[],
  snapshot: ProjectSnapshot,
  listed: ReadonlySet<string>,
  relativeJavaScript: readonly string[],
): string[] {
  const listedRepoPaths = new Set([...listed].map((path) => fromVirtualPath(path)));
  const reached = relativeJavaScript.filter((path) => !listedRepoPaths.has(path));
  return [...new Set([...importedJavaScriptInPrograms(projects, snapshot, listed), ...reached])].sort();
}

/** The analysed files whose relative imports reach each counted JavaScript file; a file reached only through the program has none. */
function importersOf(
  importedJavaScript: readonly string[],
  relativeJavaScript: ReadonlyMap<string, readonly string[]>,
): ReadonlyMap<string, readonly string[]> {
  const importers = new Map<string, readonly string[]>();
  for (const path of importedJavaScript) {
    const reachedBy = relativeJavaScript.get(path);
    if (reachedBy !== undefined) importers.set(path, reachedBy);
  }
  return importers;
}

function isUnderNodeModules(path: string): boolean {
  return path.split("/").includes("node_modules");
}

/** JavaScript sources are listed, never analysed: Coach analyses TypeScript only. */
function isJavaScriptFamily(path: string): boolean {
  return /\.(js|jsx|mjs|cjs)$/.test(path);
}

function isDefaultIncluded(path: string): boolean {
  return isTypeScriptSourcePath(path) && !path.split("/").some((segment) => segment.startsWith("."));
}

function rootScopeFor(
  root: string,
  projects: readonly Project[],
  snapshot: ProjectSnapshot,
  visited: ReadonlySet<string>,
  unlisted: readonly string[],
  listedPaths: readonly string[],
  listedJavaScript: readonly string[],
  importedJavaScript: readonly string[],
  importers: ReadonlyMap<string, readonly string[]>,
): RootScopeFact {
  const candidates = candidateFiles(root, projects, snapshot);
  const analyzedPaths: string[] = [];
  const unanalyzedPaths: string[] = [];
  for (const candidate of candidates) {
    const repoPath = fromVirtualPath(candidate) ?? candidate;
    (visited.has(candidate) ? analyzedPaths : unanalyzedPaths).push(repoPath);
  }
  analyzedPaths.sort();
  unanalyzedPaths.sort();
  const listedFiles = listedPaths.filter((path) => isWithinRoot(path, root)).length;
  return {
    root,
    candidate_files: candidates.size,
    analyzed_files: analyzedPaths.length,
    analyzed_paths: analyzedPaths.length > 0 ? analyzedPaths : undefined,
    unanalyzed_paths: unanalyzedPaths.length > 0 ? unanalyzedPaths : undefined,
    unlisted_paths: underRoot(unlisted, root),
    listed_files: listedFiles > 0 ? listedFiles : undefined,
    listed_javascript_paths: underRoot(listedJavaScript, root),
    imported_javascript_paths: underRoot(importedJavaScript, root),
    javascript_importers: importersUnderRoot(importers, root),
  };
}

/** The TypeScript files the projects whose tsconfig is under the root list. JavaScript is listed, never a candidate. */
function candidateFiles(root: string, projects: readonly Project[], snapshot: ProjectSnapshot): Set<string> {
  const candidates = new Set<string>();
  for (const project of projects) {
    const configRepoPath = fromVirtualPath(project.configFileName);
    if (configRepoPath === undefined || !isWithinRoot(configRepoPath, root)) continue;
    for (const virtualPath of project.rootFiles) {
      const canonical = snapshot.canonicalizeVirtualPath(virtualPath);
      if (!isJavaScriptFamily(canonical)) candidates.add(canonical);
    }
  }
  return candidates;
}

/** The paths under the root, or undefined when there are none, which the wire omits. */
function underRoot(paths: readonly string[], root: string): string[] | undefined {
  const held = paths.filter((path) => isWithinRoot(path, root));
  return held.length > 0 ? held : undefined;
}

function importersUnderRoot(importers: ReadonlyMap<string, readonly string[]>, root: string): Record<string, string[]> | undefined {
  const underThisRoot = [...importers].filter(([path]) => isWithinRoot(path, root));
  return underThisRoot.length > 0 ? Object.fromEntries(underThisRoot.map(([path, reachedBy]) => [path, [...reachedBy]])) : undefined;
}
