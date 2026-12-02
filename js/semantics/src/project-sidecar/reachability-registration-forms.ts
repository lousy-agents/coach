import type * as astns from "typescript/unstable/ast";

import { isLiteralPath, pathLabel, type ReceiverJudge, type RegistrationShape } from "./reachability-registration-shape.js";

export function useShape(
  call: astns.CallExpression,
  callee: astns.PropertyAccessExpression,
  ast: typeof astns,
  sf: astns.SourceFile,
  judge: ReceiverJudge,
): RegistrationShape | undefined {
  if (call.arguments.length === 0 || !judge.isExpress(callee.expression)) return undefined;
  const first = call.arguments[0];
  return isPathArgument(first, ast, judge) ? { callee, route: pathLabel(first, ast, sf), firstHandler: 1 } : { callee, route: "", firstHandler: 0 };
}

/** A path is a string, a regular expression or a string-typed value, or an array of only those; an array with a function in it is a list of handlers. */
function isPathArgument(node: astns.Expression, ast: typeof astns, judge: ReceiverJudge): boolean {
  if (ast.isArrayLiteralExpression(node)) return node.elements.every((element) => isPathValue(element, ast, judge));
  return isPathValue(node, ast, judge);
}

function isPathValue(node: astns.Expression, ast: typeof astns, judge: ReceiverJudge): boolean {
  return isLiteralPath(node, ast) || ast.isRegularExpressionLiteral(node) || judge.isStringTyped(node);
}

export function optionsRouteShape(
  call: astns.CallExpression,
  callee: astns.PropertyAccessExpression,
  ast: typeof astns,
  sf: astns.SourceFile,
): RegistrationShape | undefined {
  const options = call.arguments[0];
  if (call.arguments.length !== 1 || !ast.isObjectLiteralExpression(options)) return undefined;
  return { callee, route: optionsUrl(options, ast), firstHandler: 0 };
}

function optionsUrl(options: astns.ObjectLiteralExpression, ast: typeof astns): string {
  for (const member of options.properties) {
    if (ast.isPropertyAssignment(member) && ast.isIdentifier(member.name) && member.name.text === "url" && isLiteralPath(member.initializer, ast)) {
      return member.initializer.text;
    }
  }
  return "";
}
