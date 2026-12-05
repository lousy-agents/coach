import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { isCallToPackage } from "./reachability-package-call.js";
import { isRoutePath } from "./reachability-route-path.js";
import { receiverHasMethod, routeShapedCallee } from "./reachability-routes.js";
import type { AstCompiler } from "./reachability-types.js";
import { ROUTE_REGISTRATION_METHODS } from "./reachability-registry.js";
import type { ProjectSnapshot } from "./vfs.js";

/** A registration the search never enters: it counts among the registrations an all-clear must cover. */
export interface UnenteredRegistration {
  /** Whether a function the registration hands the framework is left unread, so that the search records the gap for it. */
  readonly handlersLeftUnread: boolean;
}

/**
 * Whether the call is shaped like a route registration the search never enters, and whether it leaves a handler unread. Such a
 * call counts among the registrations an all-clear must cover, and raises the unresolved-handler gap when it hands the
 * framework a function. The forms are a registration whose receiver the compiler cannot say has the method (an optional chain,
 * a union with undefined, a value typed any), a use call, an element-access call of a registration method, the first method call
 * on a route chain, a route call that takes an options object holding a handler, and a registration method whose path is an
 * expression of a string type. Detection is unchanged and nothing is followed: this only says what was not read.
 */
export function classifyUnenteredRegistration(call: astns.CallExpression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): UnenteredRegistration | undefined {
  const { ast } = compiler;
  const callee = routeShapedCallee(call, ast);
  if (callee !== undefined) return receiverHasMethod(callee, project) ? undefined : { handlersLeftUnread: true };
  const use = useCall(call, project, snapshot, compiler);
  if (use !== undefined) return use;
  const unread = isElementAccessRegistration(call, ast) || isRouteChainCall(call, ast) || isRouteOptionsCall(call, ast) || isNamedPathRegistration(call, project, compiler);
  return unread ? { handlersLeftUnread: true } : undefined;
}

/**
 * A use call is a registration when it has a route path and a handler, as before, or when it hands the framework a function. It
 * leaves a handler unread when it is given a function, or a call whose callee is not positively package code: unknown is not
 * package, so a first-party factory is unread code. A router held in a name and an object are not functions the search could
 * have entered, and a call to a dependency or a Node built-in is middleware it has no business entering.
 */
function useCall(call: astns.CallExpression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): UnenteredRegistration | undefined {
  const { ast } = compiler;
  const callee = call.expression;
  if (!ast.isPropertyAccessExpression(callee) || !ast.isIdentifier(callee.name) || callee.name.text !== "use") return undefined;
  const hasPath = call.arguments.length >= 1 && isRoutePath(call.arguments[0], ast);
  const handlers = hasPath ? call.arguments.slice(1) : call.arguments;
  const leavesUnread = handlers.some((handler) => isFunctionHandler(handler, project, compiler) || isCallNotToPackage(handler, project, snapshot, compiler));
  if (hasPath && call.arguments.length >= 2) return { handlersLeftUnread: leavesUnread };
  return leavesUnread ? { handlersLeftUnread: true } : undefined;
}

function isCallNotToPackage(handler: astns.Expression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): boolean {
  return compiler.ast.isCallExpression(handler) && !isCallToPackage(handler, project, snapshot, compiler);
}

/** An inline function, or a name that resolves to a function with a body in the code under analysis. */
function isFunctionHandler(handler: astns.Expression, project: Project, compiler: AstCompiler): boolean {
  const { ast, symbolFlags } = compiler;
  if (ast.isArrowFunction(handler) || ast.isFunctionExpression(handler)) return true;
  if (!ast.isIdentifier(handler)) return false;
  const symbol = project.checker.getSymbolAtLocation(handler);
  if (!symbol) return false;
  const resolved = (symbol.flags & symbolFlags.Alias) !== 0 ? project.checker.getAliasedSymbol(symbol) : symbol;
  return (resolved.declarations ?? []).some((declaration) => {
    const node = declaration.resolve(project);
    if (node === undefined) return false;
    if (ast.isFunctionDeclaration(node)) return node.body !== undefined;
    return ast.isVariableDeclaration(node) && node.initializer !== undefined && (ast.isArrowFunction(node.initializer) || ast.isFunctionExpression(node.initializer));
  });
}

/** The route call that takes an options object holding a handler, as in fastify.route({ method, url, handler }). */
function isRouteOptionsCall(call: astns.CallExpression, ast: AstCompiler["ast"]): boolean {
  const callee = call.expression;
  if (!ast.isPropertyAccessExpression(callee) || !ast.isIdentifier(callee.name) || callee.name.text !== "route") return false;
  const options = call.arguments[0];
  if (options === undefined || !ast.isObjectLiteralExpression(options)) return false;
  return options.properties.some((property) => !ast.isSpreadAssignment(property) && property.name !== undefined && ast.isIdentifier(property.name) && property.name.text === "handler");
}

function isElementAccessRegistration(call: astns.CallExpression, ast: AstCompiler["ast"]): boolean {
  const callee = call.expression;
  if (!ast.isElementAccessExpression(callee)) return false;
  const method = callee.argumentExpression;
  const named = ast.isStringLiteral(method) || ast.isNoSubstitutionTemplateLiteral(method);
  return named && ROUTE_REGISTRATION_METHODS.has(method.text) && call.arguments.length >= 2 && isRoutePath(call.arguments[0], ast);
}

/** The method call that follows a route(path) call, such as app.route("/x").get(handler); a chain of several methods counts once. */
function isRouteChainCall(call: astns.CallExpression, ast: AstCompiler["ast"]): boolean {
  const callee = call.expression;
  if (!ast.isPropertyAccessExpression(callee) || !ast.isIdentifier(callee.name) || !ROUTE_REGISTRATION_METHODS.has(callee.name.text)) return false;
  const route = callee.expression;
  if (!ast.isCallExpression(route) || !ast.isPropertyAccessExpression(route.expression)) return false;
  return ast.isIdentifier(route.expression.name) && route.expression.name.text === "route" && route.arguments.length >= 1 && isRoutePath(route.arguments[0], ast);
}

/** A registration method called with an expression whose type is a string as the path, such as `app.get(routePath, handler)` or `app.get(base + "/x", handler)`; an object first argument, as in lodash's get(object, path), is not one. */
function isNamedPathRegistration(call: astns.CallExpression, project: Project, compiler: AstCompiler): boolean {
  const { ast, typeFlags } = compiler;
  const callee = call.expression;
  if (!ast.isPropertyAccessExpression(callee) || !ast.isIdentifier(callee.name) || !ROUTE_REGISTRATION_METHODS.has(callee.name.text)) return false;
  if (call.arguments.length < 2) return false;
  const pathType = project.checker.getTypeAtLocation(call.arguments[0]);
  return pathType !== undefined && (pathType.flags & typeFlags.StringLike) !== 0;
}
