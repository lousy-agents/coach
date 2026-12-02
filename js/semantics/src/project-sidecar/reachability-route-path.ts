import type * as astns from "typescript/unstable/ast";

import type { AstCompiler } from "./reachability-types.js";

/** A route path is a string or template literal that starts with "/" or is "*": a cache's get("key", fn) is not a registration. */
export function isRoutePath(argument: astns.Expression, ast: AstCompiler["ast"]): boolean {
  const text = routePathText(argument, ast);
  return text !== undefined && (text.startsWith("/") || text === "*");
}

/** The text a path literal starts with: a string, a template without substitutions, or the head of a template with them. */
function routePathText(argument: astns.Expression, ast: AstCompiler["ast"]): string | undefined {
  if (ast.isStringLiteral(argument) || ast.isNoSubstitutionTemplateLiteral(argument)) return argument.text;
  return ast.isTemplateExpression(argument) ? argument.head.text : undefined;
}
