import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import { enterHandler } from "./reachability-handler-entry.js";
import { isHandlerArgument, receiverHasMethod } from "./reachability-handler-like.js";
import { isRoutePath } from "./reachability-route-path.js";
import { registrationHandlers } from "./reachability-registration-handlers.js";
import type { AstCompiler } from "./reachability-types.js";
import { ROUTE_REGISTRATION_METHODS } from "./reachability-registry.js";
import type { ProjectSnapshot } from "./vfs.js";

export function isRouteRegistrationCall(call: astns.CallExpression, project: Project, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  if (!ast.isPropertyAccessExpression(call.expression)) return false;
  const callee = call.expression;
  if (!ast.isIdentifier(callee.name) || !ROUTE_REGISTRATION_METHODS.has(callee.name.text)) return false;
  if (call.arguments.length < 2 || !isRoutePath(call.arguments[0], ast)) return false;
  return receiverHasMethod(callee, project) && call.arguments.some((_, index) => index > 0 && isHandlerArgument(call, index, project, compiler));
}

export function processRouteRegistration(
  call: astns.CallExpression,
  sf: astns.SourceFile,
  project: Project,
  snapshot: ProjectSnapshot,
  acc: ReachabilityAccumulator,
  compiler: AstCompiler,
): void {
  for (const handler of registrationHandlers(call, project, compiler)) {
    enterHandler(handler, call, sf, project, snapshot, acc, compiler);
  }
}

