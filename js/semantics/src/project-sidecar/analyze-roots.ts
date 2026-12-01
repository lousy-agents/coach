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
): RootScopeFact[] | undefined {
  if (!roots || roots.length === 0) return undefined;
  const normalizedRoots = [...new Set(roots.map(normalizeRoot))].sort();
  const dropRoot = testHookDropRoot !== undefined ? normalizeRoot(testHookDropRoot) : undefined;
  const listed = listedByAnyProject(projects, snapshot);
  const unlisted = unlistedSources(listed, snapshot, files);
  const listedPaths = [...listed].map((path) => fromVirtualPath(path)).filter((path): path is string => path !== undefined);
  const listedJavaScript = listedPaths.filter(isJavaScriptFamily).sort();
  return normalizedRoots
    .filter((root) => root !== dropRoot)
    .map((root) => rootScopeFor(root, projects, snapshot, visited, unlisted, listedPaths, listedJavaScript));
}

/** The files the opened projects list (rootFiles), wherever each project's tsconfig is. */
function listedByAnyProject(projects: readonly Project[], snapshot: ProjectSnapshot): Set<string> {
  const listed = new Set<string>();
  for (const project of projects) {
    for (const virtualPath of project.rootFiles) listed.add(snapshot.canonicalizeVirtualPath(virtualPath));
  }
  return listed;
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
