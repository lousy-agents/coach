import type * as astns from "typescript/unstable/ast";

import type { AstCompiler } from "./reachability-types.js";

/** A route path is any string or template literal, whatever its text says: main keys a registration on the literal alone. */
export function isRoutePath(argument: astns.Expression, ast: AstCompiler["ast"]): boolean {
  return ast.isStringLiteral(argument) || ast.isNoSubstitutionTemplateLiteral(argument) || ast.isTemplateExpression(argument);
}
