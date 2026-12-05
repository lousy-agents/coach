import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { resolveTarget, type SpecifierNode } from "./edges-resolve.js";
import { RESOLUTION_SNAPSHOT } from "./protocol.js";
import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import { isDynamicImport } from "./reachability-dynamic.js";
import { GAP_DYNAMIC_IMPORT } from "./reachability-registry.js";
import type { AstCompiler } from "./reachability-types.js";
import { toVirtualPath, type ProjectSnapshot } from "./vfs.js";

const DYNAMIC_IMPORT_IN_SEARCHED_CODE =
  "a dynamic import() in the code searched for a route handler loads a module the search does not follow, so that handler's search is incomplete";

/**
 * Records the dynamic-import gap at every import() in the first-party code searched for a handler: the file that registers it
 * and every first-party module it imports statically, transitively, which includes the file that declares the handler. Where
 * the imported value goes is not tracked, so an import() whose result reaches the handler through any holder, cast or member
 * is counted.
 */
export function recordDynamicImportsInSearchedCode(
  registrationFile: astns.SourceFile,
  project: Project,
  snapshot: ProjectSnapshot,
  acc: ReachabilityAccumulator,
  compiler: AstCompiler,
): void {
  const pending = [registrationFile];
  for (let sf = pending.pop(); sf !== undefined; sf = pending.pop()) {
    if (!acc.noteSearchedFile(sf.path)) continue;
    const file = sf;
    const visit = (node: astns.Node): void => {
      if (isDynamicImport(node, compiler.ast)) acc.recordGap(GAP_DYNAMIC_IMPORT, DYNAMIC_IMPORT_IN_SEARCHED_CODE, node, file, snapshot);
      const imported = staticallyImportedFile(node, file, project, snapshot, compiler.ast);
      if (imported) pending.push(imported);
      node.forEachChild(visit);
    };
    visit(sf);
  }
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

/** The module specifier of an import or export declaration, or of an `import x = require(...)`. */
function staticModuleSpecifier(node: astns.Node, ast: typeof astns): SpecifierNode | undefined {
  let specifier: astns.Node | undefined;
  if (ast.isImportDeclaration(node) || ast.isExportDeclaration(node)) specifier = node.moduleSpecifier;
  else if (ast.isImportEqualsDeclaration(node) && ast.isExternalModuleReference(node.moduleReference)) specifier = node.moduleReference.expression;
  return specifier && ast.isStringLiteral(specifier) ? specifier : undefined;
}
