import type * as astns from "typescript/unstable/ast";
import type { Project, Type } from "typescript/unstable/sync";

import type { AstCompiler } from "./reachability-types.js";

/**
 * What a call's first argument says about being a route path. "route": its text, its template's head or its string literal
 * type starts with "/" or is the catch-all "*", or it is a regular expression, or an array literal holding such a path.
 * "unread": a path the scan cannot read, such as a string-typed parameter, a type parameter, a template that starts with a
 * substitution, an untyped value or an array-typed value. "other": a value no route path can be, such as a cache key "k", a
 * full URL, a number or a config object.
 */
export type RoutePathKind = "route" | "unread" | "other";

export function routePathKind(path: astns.Expression, project: Project, compiler: AstCompiler): RoutePathKind {
  return writtenPathKind(path, project, compiler) ?? typedPathKind(project.checker.getTypeAtLocation(path), project, compiler);
}

/** The kind the argument's syntax decides, or undefined when only its type can. */
function writtenPathKind(path: astns.Expression, project: Project, compiler: AstCompiler): RoutePathKind | undefined {
  const { ast } = compiler;
  if (ast.isStringLiteral(path) || ast.isNoSubstitutionTemplateLiteral(path)) return pathTextKind(path.text);
  if (ast.isTemplateExpression(path)) return path.head.text === "" ? "unread" : pathTextKind(path.head.text);
  if (ast.isRegularExpressionLiteral(path)) return "route";
  if (ast.isArrayLiteralExpression(path)) return arrayPathKind(path.elements.map((element) => routePathKind(element, project, compiler)));
  return undefined;
}

function typedPathKind(type: Type | undefined, project: Project, compiler: AstCompiler): RoutePathKind {
  if (!type) return "unread";
  if (type.isStringLiteralType()) return pathTextKind(type.value);
  if (type.getSymbol()?.name === "RegExp") return "route";
  const { typeFlags } = compiler;
  if ((type.flags & typeFlags.Object) !== 0) return project.checker.isArrayLikeType(type) ? "unread" : "other";
  return (type.flags & notAPath(typeFlags)) !== 0 ? "other" : "unread";
}

/** The types no route path can have. Any other type the scan cannot narrow to a literal (a string, a type parameter, a key
 * or indexed type, a union) may hold one, so it is unread rather than other. */
function notAPath(typeFlags: AstCompiler["typeFlags"]): number {
  return (
    typeFlags.NumberLike |
    typeFlags.BooleanLike |
    typeFlags.BigIntLike |
    typeFlags.ESSymbolLike |
    typeFlags.Undefined |
    typeFlags.Null |
    typeFlags.Void |
    typeFlags.Never
  );
}

/** An array of paths, as Express takes them: a route when one element is a route path and none is unread. */
function arrayPathKind(kinds: readonly RoutePathKind[]): RoutePathKind {
  if (kinds.includes("unread")) return "unread";
  return kinds.includes("route") ? "route" : "other";
}

function pathTextKind(text: string): RoutePathKind {
  return text.startsWith("/") || text === "*" ? "route" : "other";
}

/** A route path is any string or template literal, whatever its text says: main keys a registration on the literal alone. */
export function isRoutePath(argument: astns.Expression, ast: AstCompiler["ast"]): boolean {
  return ast.isStringLiteral(argument) || ast.isNoSubstitutionTemplateLiteral(argument) || ast.isTemplateExpression(argument);
}
