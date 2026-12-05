import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { isCallToPackage } from "./reachability-package-call.js";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";

/**
 * Whether an argument handed to a registration-shaped call is a handler the search left unread: a function written in place, an
 * expression whose type has a call signature, a call to anything that is not positively package code, or an object literal whose
 * handler property is one of those. A call whose arguments are none of these hands the framework nothing to run, which is what
 * an HTTP client's get and a cache's get with a key look like.
 *
 * A value typed any, or whose type the compiler could not resolve, is not counted on its own: an unresolved import is not read
 * here, so it is a known limit and not a guess.
 */
export function isHandlerLike(argument: astns.Expression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  if (ast.isArrowFunction(argument) || ast.isFunctionExpression(argument)) return true;
  if (ast.isObjectLiteralExpression(argument)) return holdsHandlerProperty(argument, project, snapshot, compiler);
  if (ast.isCallExpression(argument)) return !isCallToPackage(argument, project, snapshot, compiler);
  return hasCallSignature(argument, project, compiler);
}

function holdsHandlerProperty(options: astns.ObjectLiteralExpression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  return options.properties.some((property) => {
    if (ast.isSpreadAssignment(property) || property.name === undefined || !ast.isIdentifier(property.name) || property.name.text !== "handler") return false;
    if (ast.isMethodDeclaration(property)) return true;
    if (ast.isPropertyAssignment(property)) return isHandlerLike(property.initializer, project, snapshot, compiler);
    return ast.isShorthandPropertyAssignment(property) && hasCallSignature(property.name, project, compiler);
  });
}

function hasCallSignature(expression: astns.Expression, project: Project, compiler: AstCompiler): boolean {
  const type = project.checker.getTypeAtLocation(expression);
  if (type === undefined || (type.flags & compiler.typeFlags.Any) !== 0) return false;
  return project.checker.getSignaturesOfType(type, compiler.signatureKind.Call).length > 0;
}
