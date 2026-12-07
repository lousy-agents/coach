import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { arrayLiteralBehind } from "./reachability-callable-value.js";
import { arrayLikeHoldsCallable, hasHandlerType } from "./reachability-handler-type.js";
import { ROUTE_REGISTRATION_METHODS, UNTRACED_ROUTE_METHODS } from "./reachability-registry.js";
import { routePathKind } from "./reachability-route-path.js";
import { receiverHasMethod } from "./reachability-routes.js";
import type { AstCompiler } from "./reachability-types.js";

/**
 * Whether call reads as an Express route registration from its syntax and its argument types alone: a route method or use, a
 * first argument that is a route path or a string the scan cannot read (see routePathKind), and a function passed after it.
 * An HTTP client's get with a config object, a cache or Redis get with a key and a callback, and use with no path are not
 * that shape. This is the one definition of the shape; a check that also asks the types about the receiver builds on it.
 */
export function looksLikeRouteRegistration(call: astns.CallExpression, project: Project, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  if (!ast.isPropertyAccessExpression(call.expression)) return false;
  const callee = call.expression;
  if (!ast.isIdentifier(callee.name) || !UNTRACED_ROUTE_METHODS.has(callee.name.text)) return false;
  const [path, ...rest] = call.arguments;
  if (!path || routePathKind(path, project, compiler) === "other") return false;
  return rest.some((argument, offset) => holdsHandler(call, offset + 1, project, compiler));
}

/** Whether the argument at index holds a handler: a function, an array literal or a spread of them, or an options object the
 * receiver's method declares a function property for. Any other object is never one, however its keys read. */
function holdsHandler(call: astns.CallExpression, index: number, project: Project, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  const argument = call.arguments[index];
  if (ast.isArrayLiteralExpression(argument)) return argument.elements.some((element) => isFunctionValued(element, project, compiler));
  if (ast.isSpreadElement(argument)) return holdsFunctions(argument.expression, project, compiler);
  if (ast.isObjectLiteralExpression(argument)) return isDeclaredHandlerOptions(argument, project, compiler);
  return isFunctionValued(argument, project, compiler);
}

/** Whether the receiver's method declares a parameter, at the position of this object literal, that carries a function in one
 * of its properties. Only then is the object the handler's holder, so an HTTP client's config object is still not a registration. */
function isDeclaredHandlerOptions(argument: astns.ObjectLiteralExpression, project: Project, compiler: AstCompiler): boolean {
  const declared = project.checker.getContextualType(argument);
  if (!declared || project.checker.getSignaturesOfType(declared, compiler.signatureKind.Call).length > 0) return false;
  const types = project.checker.getTypeOfSymbol(project.checker.getPropertiesOfType(declared));
  return types.some((type) => type !== undefined && project.checker.getSignaturesOfType(type, compiler.signatureKind.Call).length > 0);
}

/** Whether a spread value is an array whose elements are functions. */
function holdsFunctions(spread: astns.Expression, project: Project, compiler: AstCompiler): boolean {
  const literal = arrayLiteralBehind(spread, project, compiler);
  if (literal !== undefined) return literal.elements.some((element) => isFunctionValued(element, project, compiler));
  return arrayLikeHoldsCallable(spread, project, compiler);
}

/** A function written in place, or a value whose type a framework runs (see isHandlerType). A value typed any or unknown is not
 * counted, because a gap raised on this shape fails --fail-on-incomplete-coverage. */
function isFunctionValued(arg: astns.Expression, project: Project, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  if (ast.isArrowFunction(arg) || ast.isFunctionExpression(arg)) return true;
  return hasHandlerType(arg, project, compiler);
}

/** The registrations the search enters, in words, from the same method set and route-path rule isRouteRegistrationCall
 * applies, so a report that says why nothing was entered cannot drift from what is. */
export function describeEnteredRegistrations(): string {
  const methods = [...ROUTE_REGISTRATION_METHODS];
  const listed = `${methods.slice(0, -1).join(", ")} or ${methods[methods.length - 1]}`;
  return (
    `a handler registered by name with ${listed}, at a route path, on an app or router typed by express's declarations ` +
    `(for example app.get("/users", listUsers))`
  );
}
