import type * as astns from "typescript/unstable/ast";

import { optionsRouteShape, useShape } from "./reachability-registration-forms.js";
import { isLiteralPath, pathLabel, type ReceiverJudge, type RegistrationShape } from "./reachability-registration-shape.js";
import { ROUTE_REGISTRATION_METHODS } from "./reachability-registry.js";

export type { ReceiverJudge, RegistrationShape };

/**
 * How a route is registered. `<receiver>.<verb>(path, ...handlers)` and `<receiver>.route(path).<verb>(...handlers)`,
 * where more verbs may follow the first, are registrations when the path is a literal, or the receiver is known to be
 * Express, whatever the path expression is. `<express receiver>.use(...)` takes an optional path and then handlers.
 * `<receiver>.route({ ...options })` carries its handler in the options.
 */
export function registrationShape(
  call: astns.CallExpression,
  ast: typeof astns,
  sf: astns.SourceFile,
  judge: ReceiverJudge,
): RegistrationShape | undefined {
  if (!ast.isPropertyAccessExpression(call.expression) || !ast.isIdentifier(call.expression.name)) return undefined;
  const callee = call.expression;
  const method = callee.name.text;
  if (method === "use") return useShape(call, callee, ast, sf, judge);
  if (method === "route") return optionsRouteShape(call, callee, ast, sf);
  if (!ROUTE_REGISTRATION_METHODS.has(method)) return undefined;
  const first = call.arguments[0];
  if (call.arguments.length >= 2 && (isLiteralPath(first, ast) || judge.isExpress(callee.expression))) {
    return { callee, route: pathLabel(first, ast, sf), firstHandler: 1 };
  }
  const route = chainedRoute(callee.expression, ast, sf, judge);
  return route === undefined || call.arguments.length === 0 ? undefined : { callee, route, firstHandler: 0 };
}

function chainedRoute(receiver: astns.Expression, ast: typeof astns, sf: astns.SourceFile, judge: ReceiverJudge): string | undefined {
  let current = receiver;
  while (ast.isCallExpression(current) && ast.isPropertyAccessExpression(current.expression)) {
    const callee = current.expression;
    if (!ast.isIdentifier(callee.name)) return undefined;
    if (callee.name.text === "route") {
      const path = current.arguments[0];
      const named = current.arguments.length > 0 && (isLiteralPath(path, ast) || judge.isExpress(callee.expression));
      return named ? pathLabel(path, ast, sf) : undefined;
    }
    if (!ROUTE_REGISTRATION_METHODS.has(callee.name.text)) return undefined;
    current = callee.expression;
  }
  return undefined;
}
