import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { UNTRACED_ROUTE_METHODS } from "./reachability-registry.js";
import type { AstCompiler } from "./reachability-types.js";

/**
 * Whether call reads as an Express route registration from its syntax alone: a route method or use, a route path first (a
 * string literal that starts with "/", or the catch-all "*"), and a function passed after it. An HTTP client's get with a
 * config object, a cache or Redis get with a key and a callback, and use with no path are not that shape. This is the one
 * definition of the shape; a check that also asks the types about the receiver builds on it.
 */
export function looksLikeRouteRegistration(call: astns.CallExpression, project: Project, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  if (!ast.isPropertyAccessExpression(call.expression)) return false;
  const callee = call.expression;
  if (!ast.isIdentifier(callee.name) || !UNTRACED_ROUTE_METHODS.has(callee.name.text)) return false;
  const [path, ...rest] = call.arguments;
  if (!path || !ast.isStringLiteral(path) || !isRoutePath(path.text)) return false;
  return rest.some((arg) => isFunctionValued(arg, project, compiler));
}

function isRoutePath(text: string): boolean {
  return text.startsWith("/") || text === "*";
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
