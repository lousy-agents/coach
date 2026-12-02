import type * as astns from "typescript/unstable/ast";
import type { Project, Type } from "typescript/unstable/sync";

import { containsDynamicImport } from "./reachability-dynamic.js";
import { acceptsFunction, declaredParameterType, fillsRestParameter } from "./reachability-parameter-type.js";
import { routeOptionUnits } from "./reachability-route-options.js";
import type { AstCompiler } from "./reachability-types.js";

/** What the call's resolved signature says about the argument at one position. */
interface ArgumentPosition {
  /** The declared parameter type, or undefined when no signature resolved. */
  declared: Type | undefined;
  /** Whether the argument fills the rest parameter, where the compiler cannot say what a spread or an any-typed value holds. */
  atRest: boolean;
}

/**
 * Whether an argument can be a route handler: a function (an inline one, a named one, a value that is a function or undefined, or
 * the result of a call such as middleware), or an expression that resolves through a dynamic import. A value the compiler types
 * as any counts where the parameter it fills takes a function, where it is a rest parameter, or where no signature resolved: an
 * any-typed config for an HTTP client is no handler.
 */
function isHandlerLike(argument: astns.Expression, position: ArgumentPosition, project: Project, compiler: AstCompiler): boolean {
  if (containsDynamicImport(argument, compiler.ast)) return true;
  const type = project.checker.getTypeAtLocation(argument);
  const resolved = position.declared !== undefined;
  if (!type) return !resolved;
  if ((type.flags & (compiler.typeFlags.Any | compiler.typeFlags.Unknown)) !== 0) return !resolved || position.atRest || acceptsFunction(position.declared, project, compiler);
  if (acceptsFunction(type, project, compiler)) return true;
  return project.checker.isArrayLikeType(type) && (!resolved || takesArrayOrFunction(position.declared, project, compiler));
}

/** A rest parameter reaches the call as its array type, so an array argument fits a parameter that is an array or takes a function. */
function takesArrayOrFunction(declared: Type | undefined, project: Project, compiler: AstCompiler): boolean {
  return declared !== undefined && (project.checker.isArrayLikeType(declared) || acceptsFunction(declared, project, compiler));
}

/**
 * Whether the argument at index, after the path, can hold a route handler: a handler itself, an array of them (Express
 * middleware, spread or not), or route options that write a handler, a hook, or anything the search cannot take apart. An
 * object is decided by what it writes, never by the parameter type that takes it.
 */
export function isHandlerArgument(call: astns.CallExpression, index: number, project: Project, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  const argument = call.arguments[index];
  if (ast.isObjectLiteralExpression(argument)) return routeOptionUnits(argument, compiler).length > 0;
  const position: ArgumentPosition = { declared: declaredParameterType(call, index, project, compiler), atRest: fillsRestParameter(call, index, project) };
  if (ast.isArrayLiteralExpression(argument)) return argument.elements.some((element) => isHandlerLike(element, position, project, compiler));
  return isHandlerLike(argument, position, project, compiler);
}

/** Whether the receiver's type has the method the call names, as an Express app, a router and an HTTP client all do. */
export function receiverHasMethod(callee: astns.PropertyAccessExpression, project: Project): boolean {
  const receiverType = project.checker.getTypeAtLocation(callee.expression);
  return receiverType !== undefined && project.checker.getPropertyOfType(receiverType, callee.name.text) !== undefined;
}
