import type * as astns from "typescript/unstable/ast";

import { ROUTE_REGISTRATION_METHODS } from "./reachability-registry.js";

export interface RegistrationShape {
  callee: astns.PropertyAccessExpression;
  /** The route's path literal. */
  route: astns.StringLiteral;
  /** Index, among the call's arguments, of the first function the request may reach. */
  firstHandler: number;
}

/**
 * The two ways a route is registered: `<receiver>.<verb>("/path", ...handlers)`, and the chained
 * `<receiver>.route("/path").<verb>(...handlers)`, where more verbs may follow the first. The chained form has
 * no path argument of its own, so it is recognised by the `.route("/path")` call that starts the chain.
 */
export function registrationShape(call: astns.CallExpression, ast: typeof astns): RegistrationShape | undefined {
  if (!ast.isPropertyAccessExpression(call.expression)) return undefined;
  const callee = call.expression;
  if (!ast.isIdentifier(callee.name) || !ROUTE_REGISTRATION_METHODS.has(callee.name.text)) return undefined;
  const first = call.arguments[0];
  if (call.arguments.length >= 2 && ast.isStringLiteral(first)) return { callee, route: first, firstHandler: 1 };
  const route = chainedRoute(callee.expression, ast);
  if (route === undefined || call.arguments.length === 0) return undefined;
  return { callee, route, firstHandler: 0 };
}

function chainedRoute(receiver: astns.Expression, ast: typeof astns): astns.StringLiteral | undefined {
  let current = receiver;
  while (ast.isCallExpression(current) && ast.isPropertyAccessExpression(current.expression)) {
    const callee = current.expression;
    if (!ast.isIdentifier(callee.name)) return undefined;
    if (callee.name.text === "route") {
      const path = current.arguments[0];
      return current.arguments.length > 0 && ast.isStringLiteral(path) ? path : undefined;
    }
    if (!ROUTE_REGISTRATION_METHODS.has(callee.name.text)) return undefined;
    current = callee.expression;
  }
  return undefined;
}
