import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import type { AstCompiler } from "./reachability-types.js";

/**
 * What a call's first argument says about being a route path. "route": its text, its template's head or its string literal
 * type starts with "/" or is the catch-all "*", or it is a regular expression, or an array literal holding such a path.
 * "unread": a path the scan cannot read, such as a string-typed parameter, a template that starts with a substitution, an
 * untyped value or an array-typed value. "other": anything else, such as a cache key "k", a full URL or a config object.
 */
export type RoutePathKind = "route" | "unread" | "other";

export function routePathKind(path: astns.Expression, project: Project, compiler: AstCompiler): RoutePathKind {
  const { ast } = compiler;
  if (ast.isStringLiteral(path) || ast.isNoSubstitutionTemplateLiteral(path)) return pathTextKind(path.text);
  if (ast.isTemplateExpression(path)) return path.head.text === "" ? "unread" : pathTextKind(path.head.text);
  if (ast.isRegularExpressionLiteral(path)) return "route";
  if (ast.isArrayLiteralExpression(path)) return arrayPathKind(path.elements.map((element) => routePathKind(element, project, compiler)));
  const type = project.checker.getTypeAtLocation(path);
  if (!type) return "unread";
  if (type.isStringLiteralType()) return pathTextKind(type.value);
  if (type.getSymbol()?.name === "RegExp") return "route";
  const { typeFlags } = compiler;
  if ((type.flags & typeFlags.Object) !== 0 && project.checker.isArrayLikeType(type)) return "unread";
  const unreadable = typeFlags.Any | typeFlags.Unknown | typeFlags.String | typeFlags.TemplateLiteral | typeFlags.StringMapping | typeFlags.Union | typeFlags.Intersection;
  return (type.flags & unreadable) !== 0 ? "unread" : "other";
}

/** An array of paths, as Express takes them: a route when one element is a route path and none is unread. */
function arrayPathKind(kinds: readonly RoutePathKind[]): RoutePathKind {
  if (kinds.includes("unread")) return "unread";
  return kinds.includes("route") ? "route" : "other";
}

function pathTextKind(text: string): RoutePathKind {
  return text.startsWith("/") || text === "*" ? "route" : "other";
}
