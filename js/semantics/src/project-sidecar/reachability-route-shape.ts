import type * as astns from "typescript/unstable/ast";
import type { Project, TypeReference } from "typescript/unstable/sync";

import { UNTRACED_ROUTE_METHODS } from "./reachability-registry.js";
import { routePathKind } from "./reachability-route-path.js";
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

/** Whether the argument at index holds a handler: a function, or an array literal or a spread of them. An options or config
 * object is never one, however its keys read, so an HTTP client's config with a function in it is not a registration. */
function holdsHandler(call: astns.CallExpression, index: number, project: Project, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  const argument = call.arguments[index];
  if (ast.isArrayLiteralExpression(argument)) return argument.elements.some((element) => isFunctionValued(element, project, compiler));
  if (ast.isSpreadElement(argument)) return holdsFunctions(argument.expression, project, compiler);
  return isFunctionValued(argument, project, compiler);
}

/** Whether a spread value is an array whose elements are functions. */
function holdsFunctions(spread: astns.Expression, project: Project, compiler: AstCompiler): boolean {
  const type = project.checker.getTypeAtLocation(spread);
  const element = type && project.checker.isArrayLikeType(type) ? project.checker.getTypeArguments(type as TypeReference)[0] : undefined;
  return element !== undefined && project.checker.getSignaturesOfType(element, compiler.signatureKind.Call).length > 0;
}

/** Whether the receiver's type has the method the call names, as an Express app, a router and an HTTP client all do. */
export function receiverHasMethod(callee: astns.PropertyAccessExpression, project: Project): boolean {
  const receiverType = project.checker.getTypeAtLocation(callee.expression);
  return receiverType !== undefined && project.checker.getPropertyOfType(receiverType, callee.name.text) !== undefined;
}

/** A function written in place, or a value whose type has a call signature. An untyped value is not counted, because a gap
 * raised on this shape fails --fail-on-incomplete-coverage. */
function isFunctionValued(arg: astns.Expression, project: Project, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  if (ast.isArrowFunction(arg) || ast.isFunctionExpression(arg)) return true;
  const type = project.checker.getTypeAtLocation(arg);
  if (!type || (type.flags & compiler.typeFlags.Any) !== 0) return false;
  return project.checker.getSignaturesOfType(type, compiler.signatureKind.Call).length > 0;
}
