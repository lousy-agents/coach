import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { resolveTarget, type SpecifierNode } from "./edges-resolve.js";
import { RESOLUTION_SNAPSHOT } from "./protocol.js";
import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import { isDynamicImport } from "./reachability-dynamic.js";
import { GAP_DYNAMIC_IMPORT } from "./reachability-registry.js";
import type { AstCompiler } from "./reachability-types.js";
import { toVirtualPath, type ProjectSnapshot } from "./vfs.js";

export const DYNAMIC_IMPORT_IN_SEARCHED_CODE =
  "a dynamic import() in the code searched for a route handler loads a module the search does not follow, so that handler's search is incomplete";

/** What one file contributes to the code searched for a handler: the import() calls it holds and the files it imports statically. */
interface SearchedFile {
  dynamicImports: astns.CallExpression[];
  imports: astns.SourceFile[];
}

const searchedFilesByRun = new WeakMap<ReachabilityAccumulator, Map<string, SearchedFile>>();

/**
 * Records the dynamic-import gap at every import() in the first-party code searched for a handler: the file that registers it,
 * the file that declares it, and every first-party module those import statically, transitively. Where the imported value goes
 * is not tracked, so an import() whose result reaches the handler through any holder, cast or member is counted. It says whether
 * that code holds any import(), so each handler that reaches one is known not to be clean, however many handlers share it.
 */
export function recordDynamicImportsInSearchedCode(
  files: readonly astns.SourceFile[],
  project: Project,
  snapshot: ProjectSnapshot,
  acc: ReachabilityAccumulator,
  compiler: AstCompiler,
): boolean {
  const cache = searchedFilesByRun.get(acc) ?? new Map<string, SearchedFile>();
  searchedFilesByRun.set(acc, cache);
  const visited = new Set<string>();
  const pending = [...files];
  let found = false;
  for (let sf = pending.pop(); sf !== undefined; sf = pending.pop()) {
    if (visited.has(sf.path)) continue;
    visited.add(sf.path);
    const searched = cache.get(sf.path) ?? readSearchedFile(sf, project, snapshot, compiler.ast);
    cache.set(sf.path, searched);
    for (const dynamicImport of searched.dynamicImports) acc.recordGap(GAP_DYNAMIC_IMPORT, DYNAMIC_IMPORT_IN_SEARCHED_CODE, dynamicImport, sf, snapshot);
    found ||= searched.dynamicImports.length > 0;
    pending.push(...searched.imports);
  }
  return found;
}

function readSearchedFile(sf: astns.SourceFile, project: Project, snapshot: ProjectSnapshot, ast: typeof astns): SearchedFile {
  const searched: SearchedFile = { dynamicImports: [], imports: [] };
  const visit = (node: astns.Node): void => {
    if (isDynamicImport(node, ast)) searched.dynamicImports.push(node);
    const imported = staticallyImportedFile(node, sf, project, snapshot, ast);
    if (imported) searched.imports.push(imported);
    node.forEachChild(visit);
  };
  visit(sf);
  return searched;
}

function staticallyImportedFile(
  node: astns.Node,
  sf: astns.SourceFile,
  project: Project,
  snapshot: ProjectSnapshot,
  ast: typeof astns,
): astns.SourceFile | undefined {
  const specifier = staticModuleSpecifier(node, ast);
  if (!specifier) return undefined;
  const target = resolveTarget(project, specifier, specifier.text, snapshot, sf.path, true);
  if (target.resolution !== RESOLUTION_SNAPSHOT) return undefined;
  return project.program.getSourceFile(toVirtualPath(target.to.slice("file:".length)));
}

/** The module specifier of an import or export declaration, of an `import x = require(...)`, or of a `require("...")` call
 * with one string literal argument. A require of any other value is not followed. */
function staticModuleSpecifier(node: astns.Node, ast: typeof astns): SpecifierNode | undefined {
  let specifier: astns.Node | undefined;
  if (ast.isImportDeclaration(node) || ast.isExportDeclaration(node)) specifier = node.moduleSpecifier;
  else if (ast.isImportEqualsDeclaration(node) && ast.isExternalModuleReference(node.moduleReference)) specifier = node.moduleReference.expression;
  else if (isLiteralRequire(node, ast)) specifier = node.arguments[0];
  return specifier && ast.isStringLiteral(specifier) ? specifier : undefined;
}

function isLiteralRequire(node: astns.Node, ast: typeof astns): node is astns.CallExpression {
  return ast.isCallExpression(node) && ast.isIdentifier(node.expression) && node.expression.text === "require" && node.arguments.length === 1;
}
