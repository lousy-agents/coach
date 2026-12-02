import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import { containsDynamicImport } from "./reachability-dynamic.js";
import type { AstCompiler } from "./reachability-types.js";
import { GAP_DYNAMIC_IMPORT, GAP_UNRESOLVED_HANDLER, ROUTE_REGISTRATION_METHODS } from "./reachability-registry.js";
import { handlerSourceId, resolveHandlerFunction } from "./reachability-handler.js";
import { walkSourceForReachability } from "./reachability-walk.js";
import type { ProjectSnapshot } from "./vfs.js";

export function isRouteRegistrationCall(call: astns.CallExpression, project: Project, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  if (!ast.isPropertyAccessExpression(call.expression)) return false;
  const callee = call.expression;
  if (!ast.isIdentifier(callee.name) || !ROUTE_REGISTRATION_METHODS.has(callee.name.text)) return false;
  if (call.arguments.length < 2 || !ast.isStringLiteral(call.arguments[0])) return false;
  const receiverType = project.checker.getTypeAtLocation(callee.expression);
  if (!receiverType) return false;
  return project.checker.getPropertyOfType(receiverType, callee.name.text) !== undefined;
}

export function processRouteRegistration(
  call: astns.CallExpression,
  sf: astns.SourceFile,
  project: Project,
  snapshot: ProjectSnapshot,
  acc: ReachabilityAccumulator,
  compiler: AstCompiler,
): void {
  for (const handlerArg of handlerArguments(call, compiler.ast)) {
    processHandlerArgument(handlerArg, call, sf, project, snapshot, acc, compiler);
  }
}

/**
 * Every argument after the path is a function the request may reach, middleware included, so each is searched; an
 * array literal of them is unpacked one level. Searching only the first would report a route as covered while the
 * handler that holds the call was never entered.
 */
function handlerArguments(call: astns.CallExpression, ast: typeof astns): astns.Expression[] {
  const handlers: astns.Expression[] = [];
  for (let index = 1; index < call.arguments.length; index++) {
    const arg = call.arguments[index];
    if (ast.isArrayLiteralExpression(arg)) {
      handlers.push(...arg.elements);
    } else {
      handlers.push(arg);
    }
  }
  return handlers;
}

function processHandlerArgument(
  handlerArg: astns.Expression,
  call: astns.CallExpression,
  sf: astns.SourceFile,
  project: Project,
  snapshot: ProjectSnapshot,
  acc: ReachabilityAccumulator,
  compiler: AstCompiler,
): void {
  const fn = resolveHandlerFunction(handlerArg, project, compiler);
  if (fn) {
    const sourceId = handlerSourceId(fn, call, snapshot, acc, compiler.ast);
    if (sourceId && acc.noteSource(sourceId)) {
      walkSourceForReachability(fn, sourceId, acc, snapshot, project, compiler);
    }
    return;
  }
  if (containsDynamicImport(handlerArg, compiler.ast)) {
    acc.recordGap(
      GAP_DYNAMIC_IMPORT,
      "route handler is resolved through a dynamic import, so it cannot be statically added as a reachability source",
      handlerArg,
      sf,
      snapshot,
    );
    return;
  }
  acc.recordGap(
    GAP_UNRESOLVED_HANDLER,
    "route handler is neither an inline function nor a locally declared named function (e.g. a handler bound through a member access, a call result, a spread, or a variable), so it cannot be statically added as a reachability source",
    handlerArg,
    sf,
    snapshot,
  );
}
