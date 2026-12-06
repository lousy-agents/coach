import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { readHandlers } from "./reachability-handler-like.js";
import { isRoutePath } from "./reachability-route-path.js";
import { receiverHasMethod, routeShapedCallee } from "./reachability-routes.js";
import type { AstCompiler } from "./reachability-types.js";
import { ROUTE_REGISTRATION_METHODS } from "./reachability-registry.js";
import { classifyUseCall, type UnenteredRegistration } from "./reachability-use-call.js";
import type { ProjectSnapshot } from "./vfs.js";

/**
 * Whether the call is shaped like a route registration the search never enters, and whether it leaves a handler unread. Such a
 * call counts among the registrations an all-clear must cover, and raises the unresolved-handler gap only when one of the
 * arguments after its path is a handler (see isHandlerLike): a call that hands the framework nothing to run is counted and
 * raises no gap. The forms are a registration whose receiver the compiler cannot say has the method (an optional chain, a union
 * with undefined, a value typed any), a use call, an element-access call of a registration method, the first method call on a
 * route chain, a route call that takes an options object holding a handler, and a registration method whose path is a name or
 * an expression of a string type. Detection is unchanged and nothing is followed: this only says what was not read.
 */
export function classifyUnenteredRegistration(call: astns.CallExpression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): UnenteredRegistration | undefined {
  const { ast } = compiler;
  const callee = routeShapedCallee(call, ast);
  if (callee !== undefined) return receiverHasMethod(callee, project) ? undefined : unreadIfHandler(call.arguments.slice(1), project, snapshot, compiler);
  const use = classifyUseCall(call, project, snapshot, compiler);
  if (use !== undefined) return use;
  const handlers = elementAccessHandlers(call, ast) ?? routeChainHandlers(call, ast) ?? routeOptionsHandlers(call, ast) ?? namedPathHandlers(call, project, compiler);
  if (handlers === undefined) return undefined;
  const unread = unreadIfHandler(handlers.arguments, project, snapshot, compiler);
  return handlers.countsWithoutHandler || unread.handlersLeftUnread || unread.handlersUndecided ? unread : undefined;
}

/** The arguments of a registration-shaped call that could be handlers, and whether the call counts as a registration when none is. */
interface HandlerPosition {
  readonly arguments: readonly astns.Expression[];
  readonly countsWithoutHandler: boolean;
}

function unreadIfHandler(handlers: readonly astns.Expression[], project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): UnenteredRegistration {
  const reading = readHandlers(handlers, project, snapshot, compiler);
  return { handlersLeftUnread: reading.unread, handlersUndecided: reading.undecided };
}

/** The route call that takes an options object holding a handler, as in fastify.route({ method, url, handler }). */
function routeOptionsHandlers(call: astns.CallExpression, ast: AstCompiler["ast"]): HandlerPosition | undefined {
  const callee = call.expression;
  if (!ast.isPropertyAccessExpression(callee) || !ast.isIdentifier(callee.name) || callee.name.text !== "route") return undefined;
  const options = call.arguments[0];
  if (options === undefined || !ast.isObjectLiteralExpression(options)) return undefined;
  const holdsHandler = options.properties.some((property) => !ast.isSpreadAssignment(property) && property.name !== undefined && ast.isIdentifier(property.name) && property.name.text === "handler");
  return holdsHandler ? { arguments: [options], countsWithoutHandler: true } : undefined;
}

function elementAccessHandlers(call: astns.CallExpression, ast: AstCompiler["ast"]): HandlerPosition | undefined {
  const callee = call.expression;
  if (!ast.isElementAccessExpression(callee)) return undefined;
  const method = callee.argumentExpression;
  const named = ast.isStringLiteral(method) || ast.isNoSubstitutionTemplateLiteral(method);
  const registration = named && ROUTE_REGISTRATION_METHODS.has(method.text) && call.arguments.length >= 2 && isRoutePath(call.arguments[0], ast);
  return registration ? { arguments: call.arguments.slice(1), countsWithoutHandler: true } : undefined;
}

/** The method call that follows a route(path) call, such as app.route("/x").get(handler); a chain of several methods counts once. */
function routeChainHandlers(call: astns.CallExpression, ast: AstCompiler["ast"]): HandlerPosition | undefined {
  const callee = call.expression;
  if (!ast.isPropertyAccessExpression(callee) || !ast.isIdentifier(callee.name) || !ROUTE_REGISTRATION_METHODS.has(callee.name.text)) return undefined;
  const route = callee.expression;
  if (!ast.isCallExpression(route) || !ast.isPropertyAccessExpression(route.expression)) return undefined;
  const registration = ast.isIdentifier(route.expression.name) && route.expression.name.text === "route" && route.arguments.length >= 1 && isRoutePath(route.arguments[0], ast);
  return registration ? { arguments: call.arguments, countsWithoutHandler: true } : undefined;
}

/**
 * A registration method called with a name or an expression whose type is a string as the path, such as `app.get(routePath,
 * handler)` or `app.get(base + "/x", handler)`; an object first argument, as in lodash's get(object, path), is not one. A name
 * counts as a registration whatever follows it, as it always has. An expression counts only when a handler follows, because an
 * HTTP client's get with a computed URL and a config object is not a registration.
 */
function namedPathHandlers(call: astns.CallExpression, project: Project, compiler: AstCompiler): HandlerPosition | undefined {
  const { ast, typeFlags } = compiler;
  const callee = call.expression;
  if (!ast.isPropertyAccessExpression(callee) || !ast.isIdentifier(callee.name) || !ROUTE_REGISTRATION_METHODS.has(callee.name.text)) return undefined;
  if (call.arguments.length < 2) return undefined;
  const path = call.arguments[0];
  const pathType = project.checker.getTypeAtLocation(path);
  if (pathType === undefined || (pathType.flags & typeFlags.StringLike) === 0) return undefined;
  return { arguments: call.arguments.slice(1), countsWithoutHandler: ast.isIdentifier(path) };
}
