import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { UNTRACED_ROUTE_METHODS } from "./reachability-registry.js";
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

/** Whether a spread value is an array whose elements are functions. The element type is read through the number index, because
 * an array-like value need not be a type reference, and the checker's getTypeArguments panics on one that is not. */
function holdsFunctions(spread: astns.Expression, project: Project, compiler: AstCompiler): boolean {
  const literal = arrayLiteralBehind(spread, project, compiler);
  if (literal !== undefined) return literal.elements.some((element) => isFunctionValued(element, project, compiler));
  const type = project.checker.getTypeAtLocation(spread);
  if (!type || !project.checker.isArrayLikeType(type)) return false;
  const numberIndex = project.checker.getIndexInfosOfType(type).find((info) => (info.keyType.flags & compiler.typeFlags.NumberLike) !== 0);
  return numberIndex !== undefined && project.checker.getSignaturesOfType(numberIndex.valueType, compiler.signatureKind.Call).length > 0;
}

/** The array literal a spread name was declared with. The checker types such a name as a union the native API cannot take apart,
 * so the declaration is the only place its elements can be read. */
function arrayLiteralBehind(spread: astns.Expression, project: Project, compiler: AstCompiler): astns.ArrayLiteralExpression | undefined {
  const { ast } = compiler;
  if (!ast.isIdentifier(spread)) return undefined;
  const declaration = project.checker.getSymbolAtLocation(spread)?.declarations?.[0]?.resolve(project);
  const initializer = declaration !== undefined && ast.isVariableDeclaration(declaration) ? declaration.initializer : undefined;
  return initializer !== undefined && ast.isArrayLiteralExpression(initializer) ? initializer : undefined;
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
