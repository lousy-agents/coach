import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { ROUTE_REGISTRATION_METHODS, UNTRACED_ROUTE_METHODS } from "./reachability-registry.js";
import { isHandlerArgument, receiverHasMethod } from "./reachability-handler-like.js";
import { routePathKind } from "./reachability-route-path.js";
import { routeOptionHandlers } from "./reachability-route-options.js";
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

/** Whether the argument at index holds a handler: a function, as for a single argument; handlers in an array literal or a
 * spread, decided as a route registration decides them (isHandlerArgument); or route options that name a handler or a hook.
 * An options object counts by its declared parameter on a receiver whose method resolved, and only by a handler or hook key
 * otherwise, so an HTTP client's config with a validateStatus function on an untyped client is not a registration. */
function holdsHandler(call: astns.CallExpression, index: number, project: Project, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  const argument = call.arguments[index];
  if (ast.isArrayLiteralExpression(argument) || ast.isSpreadElement(argument)) return isHandlerArgument(call, index, project, compiler);
  if (ast.isObjectLiteralExpression(argument)) {
    const callee = call.expression as astns.PropertyAccessExpression;
    return receiverHasMethod(callee, project) ? isHandlerArgument(call, index, project, compiler) : routeOptionHandlers(argument, compiler, { declares: () => true, declaresAnyHandlerOrHook: false }).length > 0;
  }
  return isFunctionValued(argument, project, compiler);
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
