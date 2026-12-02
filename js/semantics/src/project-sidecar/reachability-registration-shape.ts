import type * as astns from "typescript/unstable/ast";

export interface RegistrationShape {
  callee: astns.PropertyAccessExpression;
  /** The path as written, or "" when the registration has none: it names an inline handler's id. */
  route: string;
  /** Index, among the call's arguments, of the first function the request may reach. */
  firstHandler: number;
}

/** What the checker says about an expression, which the shape of a registration depends on. */
export interface ReceiverJudge {
  /** The expression is typed by Express's own declarations. */
  isExpress(expression: astns.Expression): boolean;
  /** The expression has a string type, so it can only be a path. */
  isStringTyped(expression: astns.Expression): boolean;
}

export function isLiteralPath(node: astns.Node | undefined, ast: typeof astns): node is astns.StringLiteral | astns.NoSubstitutionTemplateLiteral {
  return node !== undefined && (ast.isStringLiteral(node) || ast.isNoSubstitutionTemplateLiteral(node));
}

export function pathLabel(node: astns.Expression, ast: typeof astns, sf: astns.SourceFile): string {
  if (isLiteralPath(node, ast)) return node.text;
  return sf.text.slice(node.getStart(sf), node.end).replace(/\s+/g, " ").trim();
}
