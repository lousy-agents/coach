import type * as astns from "typescript/unstable/ast";
import type { Project, Type } from "typescript/unstable/sync";

import { containsDynamicImport } from "./reachability-dynamic.js";
import { acceptsFunction, declaredParameterType, takesHandlerOption } from "./reachability-parameter-type.js";
import { routeOptionHandlers } from "./reachability-route-options.js";
import type { AstCompiler } from "./reachability-types.js";

/**
 * Whether an argument can be a route handler: a function (an inline one, a named one, a value that is a function or undefined, or
 * the result of a call such as middleware), or an expression that resolves through a dynamic import. A value the compiler types
 * as any counts only where the parameter it fills takes a function, or where no signature resolved: an any-typed config for an
 * HTTP client is no handler.
 */
function isHandlerLike(argument: astns.Expression, declared: Type | undefined, signatureResolved: boolean, project: Project, compiler: AstCompiler): boolean {
  if (containsDynamicImport(argument, compiler.ast)) return true;
  const type = project.checker.getTypeAtLocation(argument);
  if (!type) return !signatureResolved;
  if ((type.flags & compiler.typeFlags.Any) !== 0) return signatureResolved ? acceptsFunction(declared, project, compiler) : true;
  if (acceptsFunction(type, project, compiler)) return true;
  return project.checker.isArrayLikeType(type) && (signatureResolved ? takesArrayOrFunction(declared, project, compiler) : true);
}

/** A rest parameter reaches the call as its array type, so an array argument fits a parameter that is an array or takes a function. */
function takesArrayOrFunction(declared: Type | undefined, project: Project, compiler: AstCompiler): boolean {
  return declared !== undefined && (project.checker.isArrayLikeType(declared) || acceptsFunction(declared, project, compiler));
}

/**
 * Whether the argument at index, after the path, can hold a route handler: a handler itself, an array of them (Express
 * middleware, spread or not), or route options that carry a handler or a hook (a Fastify `{ handler }`, `{ preHandler }`). The
 * decision rests on the resolved signature, so a config object that merely has a function in it (an HTTP client's
 * `validateStatus`) is no registration. Where no signature resolved, an object with a function in it still counts.
 */
export function isHandlerArgument(call: astns.CallExpression, index: number, project: Project, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  const argument = call.arguments[index];
  const declared = declaredParameterType(call, index, project, compiler);
  const resolved = declared !== undefined;
  if (ast.isArrayLiteralExpression(argument)) return argument.elements.some((element) => isHandlerLike(element, declared, resolved, project, compiler));
  if (ast.isObjectLiteralExpression(argument)) return isHandlerOptions(argument, declared, project, compiler);
  return isHandlerLike(argument, declared, resolved, project, compiler);
}

function isHandlerOptions(options: astns.ObjectLiteralExpression, declared: Type | undefined, project: Project, compiler: AstCompiler): boolean {
  if (routeOptionHandlers(options, compiler).length > 0) return true;
  return declared === undefined ? options.properties.some((property) => isHandlerProperty(property, project, compiler)) : takesHandlerOption(declared, project, compiler);
}

function isHandlerProperty(property: astns.ObjectLiteralElementLike, project: Project, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  if (ast.isMethodDeclaration(property)) return true;
  return ast.isPropertyAssignment(property) && isHandlerLike(property.initializer, undefined, false, project, compiler);
}

/** Whether the receiver's type has the method the call names, as an Express app, a router and an HTTP client all do. */
export function receiverHasMethod(callee: astns.PropertyAccessExpression, project: Project): boolean {
  const receiverType = project.checker.getTypeAtLocation(callee.expression);
  return receiverType !== undefined && project.checker.getPropertyOfType(receiverType, callee.name.text) !== undefined;
}
