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
  const hasPath = isLiteralPath(first, ast) || ast.isRegularExpressionLiteral(first) || ast.isArrayLiteralExpression(first) || judge.isStringTyped(first);
  return hasPath ? { callee, route: pathLabel(first, ast, sf), firstHandler: 1 } : { callee, route: "", firstHandler: 0 };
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
