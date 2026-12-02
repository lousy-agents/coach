import type * as astns from "typescript/unstable/ast";

import type { RegistrationShape } from "./reachability-registration.js";

/** One thing a registration passes that might be a function the request reaches. */
export interface HandlerCandidate {
  node: astns.Node;
  /**
   * The candidate sits where a handler is expected, so a call or something unresolvable there is reported. A value in
   * an options object that is not named like a hook is only searched when it is a function, and skipped otherwise.
   */
  expected: boolean;
}

const HOOK_PROPERTY_NAMES = new Set([
  "handler",
  "errorHandler",
  "onRequest",
  "onRequestAbort",
  "preParsing",
  "preValidation",
  "preHandler",
  "preSerialization",
  "onSend",
  "onResponse",
  "onError",
  "onTimeout",
]);

/**
 * Every argument that is not the path is a function the request may reach, middleware included, so each is a candidate; an
 * array literal of them is unpacked one level, and an options object contributes the values of its properties.
 */
export function handlerCandidates(call: astns.CallExpression, shape: RegistrationShape, ast: typeof astns): HandlerCandidate[] {
  const candidates: HandlerCandidate[] = [];
  for (let index = shape.firstHandler; index < call.arguments.length; index++) {
    const arg = call.arguments[index];
    if (ast.isArrayLiteralExpression(arg)) {
      for (const element of arg.elements) candidates.push({ node: element, expected: true });
    } else if (ast.isObjectLiteralExpression(arg)) {
      candidates.push(...optionCandidates(arg, ast));
    } else {
      candidates.push({ node: arg, expected: true });
    }
  }
  return candidates;
}

function optionCandidates(options: astns.ObjectLiteralExpression, ast: typeof astns): HandlerCandidate[] {
  const candidates: HandlerCandidate[] = [];
  for (const member of options.properties) {
    if (ast.isMethodDeclaration(member)) {
      candidates.push({ node: member, expected: true });
    } else if (ast.isPropertyAssignment(member)) {
      candidates.push(...optionValues(member.name, member.initializer, ast));
    } else if (ast.isShorthandPropertyAssignment(member)) {
      candidates.push({ node: member, expected: isHookName(member.name, ast) });
    }
  }
  return candidates;
}

function isHookName(name: astns.Node, ast: typeof astns): boolean {
  return (ast.isIdentifier(name) || ast.isStringLiteral(name)) && HOOK_PROPERTY_NAMES.has(name.text);
}

function optionValues(name: astns.Node, value: astns.Expression, ast: typeof astns): HandlerCandidate[] {
  const expected = isHookName(name, ast);
  const values = ast.isArrayLiteralExpression(value) ? [...value.elements] : [value];
  return values.map((node) => ({ node, expected }));
}
