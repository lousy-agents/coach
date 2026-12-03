import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import { enterHandler } from "./reachability-handler-entry.js";
import { isRoutePath } from "./reachability-route-path.js";
import type { AstCompiler } from "./reachability-types.js";
import { ROUTE_REGISTRATION_METHODS } from "./reachability-registry.js";
import type { ProjectSnapshot } from "./vfs.js";

/** The method call shaped like a route registration: a registration method and a route path, then at least one more argument. */
function routeShapedCallee(call: astns.CallExpression, ast: AstCompiler["ast"]): astns.PropertyAccessExpression | undefined {
  if (!ast.isPropertyAccessExpression(call.expression)) return undefined;
  const callee = call.expression;
  if (!ast.isIdentifier(callee.name) || !ROUTE_REGISTRATION_METHODS.has(callee.name.text)) return undefined;
  return call.arguments.length >= 2 && isRoutePath(call.arguments[0], ast) ? callee : undefined;
}

function receiverHasMethod(callee: astns.PropertyAccessExpression, project: Project): boolean {
  const receiverType = project.checker.getTypeAtLocation(callee.expression);
  return receiverType !== undefined && project.checker.getPropertyOfType(receiverType, callee.name.text) !== undefined;
}

export function isRouteRegistrationCall(call: astns.CallExpression, project: Project, compiler: AstCompiler): boolean {
  const callee = routeShapedCallee(call, compiler.ast);
  return callee !== undefined && receiverHasMethod(callee, project);
}

/**
 * A call shaped like a route registration whose receiver the compiler cannot say has the method, such as an optional
 * chain or a union with undefined. The search never enters it, so it counts among the registrations an all-clear must cover
 * and raises no gap of its own.
 */
export function isUnrecognisedRouteRegistrationCall(call: astns.CallExpression, project: Project, compiler: AstCompiler): boolean {
  const callee = routeShapedCallee(call, compiler.ast);
  return callee !== undefined && !receiverHasMethod(callee, project);
}

/**
 * Enters every argument after the path: a name that resolves to a function declaration, or each element of an array literal of
 * them, is searched. Anything else (an inline function, an options or config object of any type, a call result) is one handler
 * the search does not enter, counted as not searched and never read as clean. The registration counts as searched when it
 * entered every one of them and none of the walks met a gap.
 */
export function processRouteRegistration(
  call: astns.CallExpression,
  sf: astns.SourceFile,
  project: Project,
  snapshot: ProjectSnapshot,
  acc: ReachabilityAccumulator,
  compiler: AstCompiler,
): void {
  acc.recordRegistration();
  const handlers = call.arguments.slice(1).flatMap((argument) => (compiler.ast.isArrayLiteralExpression(argument) ? [...argument.elements] : [argument]));
  const sources = handlers.map((handler) => enterHandler(handler, sf, project, snapshot, acc, compiler));
  const searched = sources.length > 0 && sources.every((source) => source !== undefined && !acc.uncleanSources.has(source));
  if (searched) acc.recordSearchedRegistration();
}
