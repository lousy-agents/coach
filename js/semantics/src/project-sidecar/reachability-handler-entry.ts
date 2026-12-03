import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import { containsDynamicImport } from "./reachability-dynamic.js";
import type { RegistrationUnit } from "./reachability-route-options.js";
import type { AstCompiler } from "./reachability-types.js";
import { handlerSourceId, resolveHandlerFunction } from "./reachability-handler.js";
import { GAP_DYNAMIC_IMPORT, GAP_LOCAL_CALL_NOT_FOLLOWED, GAP_UNRESOLVED_HANDLER } from "./reachability-registry.js";
import { walkSourceForReachability } from "./reachability-walk.js";
import type { ProjectSnapshot } from "./vfs.js";

/** Enters one handler node a registration hands the search: walks the function it names, or records why it could not. */
export function enterHandler(
  unit: RegistrationUnit,
  registration: astns.CallExpression,
  sf: astns.SourceFile,
  project: Project,
  snapshot: ProjectSnapshot,
  acc: ReachabilityAccumulator,
  compiler: AstCompiler,
): void {
  const handler = unit.node;
  if (unit.bound) {
    acc.recordGap(
      GAP_LOCAL_CALL_NOT_FOLLOWED,
      compiler.ast.isSpreadAssignment(handler)
        ? "route options were not followed: a spread in them cannot be resolved to its properties, so the handlers and hooks it adds were not searched"
        : "route options were not followed: a hook in them is written through a type the search does not read, so it was not searched",
      handler,
      sf,
      snapshot,
    );
    return;
  }
  const resolved = resolveHandlerFunction(handler, project, compiler);
  if (resolved) {
    const sourceId = handlerSourceId(resolved, registration, snapshot, acc, compiler.ast);
    if (sourceId && acc.noteSource(sourceId)) {
      walkSourceForReachability(resolved.fn, sourceId, acc, snapshot, project, compiler);
    }
    return;
  }
  if (containsDynamicImport(handler, compiler.ast)) {
    acc.recordGap(
      GAP_DYNAMIC_IMPORT,
      "route handler is resolved through a dynamic import, so it cannot be statically added as a reachability source",
      handler,
      sf,
      snapshot,
    );
    return;
  }
  acc.recordGap(
    GAP_UNRESOLVED_HANDLER,
    "route handler is neither an inline function, a named function, nor a const or unwritten let holding one (e.g. a handler bound through a member access, a call result, or a reassigned variable), so it cannot be statically added as a reachability source",
    handler,
    sf,
    snapshot,
  );
}
