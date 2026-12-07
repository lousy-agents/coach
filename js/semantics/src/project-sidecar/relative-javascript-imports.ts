import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { relativeJavaScriptResolver } from "./javascript-on-disk-resolution.js";
import { relativeSpecifiers } from "./relative-specifiers.js";
import type { ProjectSnapshot } from "./vfs.js";

/**
 * The first-party JavaScript files a relative import in an analysed file reaches, whatever the tsconfig says (#1180(b)),
 * each with the analysed files whose imports reach it.
 * The request names the JavaScript on disk under the roots, so a file outside them is never named. A type-only import is
 * not an import of the file, and a file the project reaches but does not list is not analysed, so its imports are not read.
 */
export function relativeJavaScriptImports(
  projects: readonly Project[],
  snapshot: ProjectSnapshot,
  visited: ReadonlySet<string>,
  javaScriptOnDisk: readonly string[],
  ast: typeof astns,
): Map<string, string[]> {
  const reached = new Map<string, Set<string>>();
  if (javaScriptOnDisk.length === 0) return new Map();
  const resolve = relativeJavaScriptResolver(snapshot, javaScriptOnDisk);
  for (const { sourceFile, virtualPath } of analysedSourceFiles(projects, snapshot, visited)) {
    const directory = virtualPath.slice(0, virtualPath.lastIndexOf("/"));
    for (const specifier of relativeSpecifiers(sourceFile, ast)) {
      const repoPath = resolve(directory, specifier);
      if (repoPath === undefined) continue;
      const importers = reached.get(repoPath) ?? new Set<string>();
      importers.add(snapshot.toRepoPath(virtualPath) ?? virtualPath);
      reached.set(repoPath, importers);
    }
  }
  return new Map([...reached].map(([javaScript, importers]) => [javaScript, [...importers].sort()]));
}

function* analysedSourceFiles(
  projects: readonly Project[],
  snapshot: ProjectSnapshot,
  visited: ReadonlySet<string>,
): Generator<{ sourceFile: astns.SourceFile; virtualPath: string }> {
  const done = new Set<string>();
  for (const project of projects) {
    for (const rootFile of project.rootFiles) {
      const canonical = snapshot.canonicalizeVirtualPath(rootFile);
      if (!visited.has(canonical) || done.has(canonical)) continue;
      const sourceFile = project.program.getSourceFile(rootFile) ?? project.program.getSourceFile(canonical);
      if (sourceFile === undefined) continue;
      done.add(canonical);
      yield { sourceFile, virtualPath: canonical };
    }
  }
}
