import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { resolveTarget, type SpecifierNode } from "./edges-resolve.js";
import { isEstablishedPackage } from "./established-packages.js";
import { RESOLUTION_SNAPSHOT } from "./protocol.js";
import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import { isDynamicImport } from "./reachability-dynamic.js";
import { GAP_DYNAMIC_IMPORT, GAP_UNESTABLISHED_IMPORT } from "./reachability-registry.js";
import type { AstCompiler } from "./reachability-types.js";
import { isTypeOnlyExportDeclaration, isTypeOnlyImportClause } from "./type-only.js";
import { toVirtualPath, type ProjectSnapshot } from "./vfs.js";

export const DYNAMIC_IMPORT_IN_SEARCHED_CODE =
  "a dynamic import() in the code searched for a route handler loads a module the search does not follow, so that handler's search is incomplete";

export const unestablishedImportMessage = (specifier: string): string =>
  `a static import of "${specifier}" in the code searched for a route handler resolves to no first-party file and names no built-in module or declared dependency, so the search never reads it and that handler's search is incomplete`;

/** What one file contributes to the code searched for a handler: the import() calls it holds, the files it imports statically,
 * and the value imports that name no file in the snapshot and no module the project establishes outside it. */
interface SearchedFile {
  dynamicImports: astns.CallExpression[];
  imports: astns.SourceFile[];
  unestablishedImports: SpecifierNode[];
}

/** Which of the two gaps a search records. A handler the walk never entered has no body whose import() calls matter, but the
 * file that registers it is still code the search covers. */
interface SearchedGapKinds {
  dynamicImports: boolean;
}

const BOTH_KINDS: SearchedGapKinds = { dynamicImports: true };
export const UNESTABLISHED_ONLY: SearchedGapKinds = { dynamicImports: false };

interface StaticImport {
  file?: astns.SourceFile;
  unestablished?: SpecifierNode;
}

const searchedFilesByRun = new WeakMap<ReachabilityAccumulator, Map<string, SearchedFile>>();

/**
 * Records a gap at every import in the first-party code searched for a handler that the search does not follow: the file that
 * registers it, the file that declares it, and every first-party module those import statically, transitively. An import() is
 * the dynamic-import gap, where the imported value goes is not tracked, so one whose result reaches the handler through any
 * holder, cast or member is counted. A static value import that resolves to no file in the snapshot, and is neither a built-in
 * module nor a package a package.json on the importing file's directory chain declares, is the unestablished-import gap. It says
 * whether that code holds any such import, so each handler that reaches one is known not to be clean, however many share it.
 */
export function recordUnfollowedImportsInSearchedCode(
  files: readonly astns.SourceFile[],
  project: Project,
  snapshot: ProjectSnapshot,
  acc: ReachabilityAccumulator,
  compiler: AstCompiler,
  kinds: SearchedGapKinds = BOTH_KINDS,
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
    const dynamicImports = kinds.dynamicImports ? searched.dynamicImports : [];
    for (const dynamicImport of dynamicImports) acc.recordGap(GAP_DYNAMIC_IMPORT, DYNAMIC_IMPORT_IN_SEARCHED_CODE, dynamicImport, sf, snapshot);
    for (const specifier of searched.unestablishedImports) {
      acc.recordGap(GAP_UNESTABLISHED_IMPORT, unestablishedImportMessage(specifier.text), specifier, sf, snapshot);
    }
    found ||= dynamicImports.length > 0 || searched.unestablishedImports.length > 0;
    pending.push(...searched.imports);
  }
  return found;
}

function readSearchedFile(sf: astns.SourceFile, project: Project, snapshot: ProjectSnapshot, ast: typeof astns): SearchedFile {
  const searched: SearchedFile = { dynamicImports: [], imports: [], unestablishedImports: [] };
  const visit = (node: astns.Node): void => {
    if (isDynamicImport(node, ast)) searched.dynamicImports.push(node);
    const imported = staticImportOf(node, sf, project, snapshot, ast);
    if (imported.file) searched.imports.push(imported.file);
    if (imported.unestablished) searched.unestablishedImports.push(imported.unestablished);
    node.forEachChild(visit);
  };
  visit(sf);
  return searched;
}

function staticImportOf(
  node: astns.Node,
  sf: astns.SourceFile,
  project: Project,
  snapshot: ProjectSnapshot,
  ast: typeof astns,
): StaticImport {
  const specifier = staticModuleSpecifier(node, ast);
  if (!specifier) return {};
  const target = resolveTarget(project, specifier, specifier.text, snapshot, sf.path, true);
  if (target.resolution === RESOLUTION_SNAPSHOT) {
    return { file: project.program.getSourceFile(toVirtualPath(target.to.slice("file:".length))) };
  }
  const importerRepoPath = snapshot.toRepoPath(sf.path);
  const established = importerRepoPath === undefined || isEstablishedPackage(specifier.text, importerRepoPath, snapshot.declaredDependencies);
  return established || carriesNoValue(node, ast) ? {} : { unestablished: specifier };
}

/** An import or re-export marked type-only is erased, so it loads nothing at run time. */
function carriesNoValue(node: astns.Node, ast: typeof astns): boolean {
  if (ast.isImportDeclaration(node)) return isTypeOnlyImportClause(node.importClause, ast);
  if (ast.isExportDeclaration(node)) return isTypeOnlyExportDeclaration(node, ast);
  return ast.isImportEqualsDeclaration(node) && node.isTypeOnly;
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
