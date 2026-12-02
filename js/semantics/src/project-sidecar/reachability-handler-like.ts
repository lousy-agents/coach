import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { containsDynamicImport } from "./reachability-dynamic.js";
import type { AstCompiler } from "./reachability-types.js";

/**
 * Whether the second argument can be a route handler: a function (an inline one, a named one, or the result of a call such as
 * middleware), a value the compiler cannot type, or an expression that resolves through a dynamic import. An object or a
 * literal is not, so a client call such as http.post("/x", { a: 1 }) is no route registration.
 */
export function isHandlerLike(handlerArg: astns.Expression, project: Project, compiler: AstCompiler): boolean {
  if (containsDynamicImport(handlerArg, compiler.ast)) return true;
  const type = project.checker.getTypeAtLocation(handlerArg);
  if (!type) return true;
  if ((type.flags & compiler.typeFlags.Any) !== 0) return true;
  return project.checker.getSignaturesOfType(type, compiler.signatureKind.Call).length > 0;
}

/**
 * Whether an argument after the path can hold a route handler: a handler itself, an array of them (Express middleware), or route
 * options with a function in them (a Fastify hook). A route's handler need not be the first argument, so a registration is a call
 * with any such argument.
 */
export function isHandlerArgument(argument: astns.Expression, project: Project, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  if (ast.isArrayLiteralExpression(argument)) return argument.elements.some((element) => isHandlerLike(element, project, compiler));
  if (ast.isObjectLiteralExpression(argument)) return argument.properties.some((property) => isHandlerProperty(property, project, compiler));
  return isHandlerLike(argument, project, compiler);
}

function isHandlerProperty(property: astns.ObjectLiteralElementLike, project: Project, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  if (ast.isMethodDeclaration(property)) return true;
  return ast.isPropertyAssignment(property) && isHandlerLike(property.initializer, project, compiler);
}

/** Whether the receiver's type has the method the call names, as an Express app, a router and an HTTP client all do. */
export function receiverHasMethod(callee: astns.PropertyAccessExpression, project: Project): boolean {
  const receiverType = project.checker.getTypeAtLocation(callee.expression);
  return receiverType !== undefined && project.checker.getPropertyOfType(receiverType, callee.name.text) !== undefined;
}
