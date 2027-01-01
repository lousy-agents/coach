import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { siteOf, type ReachabilityAccumulator } from "./reachability-accumulator.js";
import { containsDynamicImport } from "./reachability-dynamic.js";
import { handlerSourceId, resolveHandlerFunction } from "./reachability-handler.js";
import type { AstCompiler } from "./reachability-types.js";
import { GAP_DYNAMIC_IMPORT, GAP_UNRESOLVED_HANDLER } from "./reachability-registry.js";
import { recordUnfollowedImportsInSearchedCode, UNESTABLISHED_ONLY } from "./reachability-searched-imports.js";
import { walkSourceForReachability } from "./reachability-walk.js";
import type { ProjectSnapshot } from "./vfs.js";

/**
 * Enters one handler node a registration hands the search: walks the function it names, or records why it could not. It says
 * the id of the source it entered, or undefined when it did not enter one. A registration recognised by the origin of its
 * receiver makes every fact from its handlers specifier-matched.
 */
export function enterHandler(
  handler: astns.Node,
  registration: astns.CallExpression,
  sf: astns.SourceFile,
  project: Project,
  snapshot: ProjectSnapshot,
  acc: ReachabilityAccumulator,
  compiler: AstCompiler,
  bySpecifier = false,
): string | undefined {
  const resolved = resolveHandlerFunction(handler, project, compiler);
  if (resolved) {
    const sourceId = handlerSourceId(resolved, registration, snapshot, acc, compiler.ast);
    if (sourceId && bySpecifier) acc.noteSpecifierSource(sourceId);
    if (sourceId && acc.noteSource(sourceId)) {
      walkSourceForReachability(resolved.fn, sourceId, acc, snapshot, project, compiler);
    }
    if (sourceId && recordUnfollowedImportsInSearchedCode([sf, resolved.fn.getSourceFile()], project, snapshot, acc, compiler)) {
      acc.recordUncleanSource(sourceId);
    }
    return sourceId;
  }
  recordUnfollowedImportsInSearchedCode([sf], project, snapshot, acc, compiler, UNESTABLISHED_ONLY);
  if (containsDynamicImport(handler, compiler.ast)) {
    acc.recordGap(
      GAP_DYNAMIC_IMPORT,
      `route handler is resolved through a dynamic import, so it cannot be statically added as a reachability source (at ${siteOf(handler, sf, snapshot)})`,
      handler,
      sf,
      snapshot,
    );
    return undefined;
  }
  acc.recordGap(
    GAP_UNRESOLVED_HANDLER,
    `route handler is neither an inline function, a named function, nor a const or unwritten let holding one (e.g. a handler bound through a member access, a call result, or a reassigned variable), so it cannot be statically added as a reachability source (at ${siteOf(handler, sf, snapshot)})`,
    handler,
    sf,
    snapshot,
  );
  return undefined;
}
