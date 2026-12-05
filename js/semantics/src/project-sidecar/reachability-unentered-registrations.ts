import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { isRoutePath } from "./reachability-route-path.js";
import { receiverHasMethod, routeShapedCallee } from "./reachability-routes.js";
import type { AstCompiler } from "./reachability-types.js";
import { ROUTE_REGISTRATION_METHODS } from "./reachability-registry.js";

/**
 * Whether the call is shaped like a route registration the search never enters, so that it counts among the registrations an
 * all-clear must cover and raises no gap of its own: a registration whose receiver the compiler cannot say has the method (an
 * optional chain, a union with undefined, a value typed any), a use call with a route path, an element-access call of a
 * registration method, the first method call on a route chain, and a registration method whose path is a name of a string type.
 * Detection is unchanged: this only withholds a sentence.
 */
export function isUnenteredRegistrationCall(call: astns.CallExpression, project: Project, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  const callee = routeShapedCallee(call, ast);
  if (callee !== undefined) return !receiverHasMethod(callee, project);
  return isUseCallWithRoutePath(call, ast) || isElementAccessRegistration(call, ast) || isRouteChainCall(call, ast) || isNamedPathRegistration(call, project, compiler);
}

function isUseCallWithRoutePath(call: astns.CallExpression, ast: AstCompiler["ast"]): boolean {
  const callee = call.expression;
  return ast.isPropertyAccessExpression(callee) && ast.isIdentifier(callee.name) && callee.name.text === "use" && call.arguments.length >= 2 && isRoutePath(call.arguments[0], ast);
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

/** A registration method called with a name whose type is a string as the path, such as `app.get(routePath, handler)`; an object first argument, as in lodash's get(object, path), is not one. */
function isNamedPathRegistration(call: astns.CallExpression, project: Project, compiler: AstCompiler): boolean {
  const { ast, typeFlags } = compiler;
  const callee = call.expression;
  if (!ast.isPropertyAccessExpression(callee) || !ast.isIdentifier(callee.name) || !ROUTE_REGISTRATION_METHODS.has(callee.name.text)) return false;
  if (call.arguments.length < 2 || !ast.isIdentifier(call.arguments[0])) return false;
  const pathType = project.checker.getTypeAtLocation(call.arguments[0]);
  return pathType !== undefined && (pathType.flags & typeFlags.StringLike) !== 0;
}
