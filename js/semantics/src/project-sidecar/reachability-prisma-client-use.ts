import type * as astns from "typescript/unstable/ast";

import type { OriginContext } from "./reachability-origin.js";
import { PRISMA_CLIENT_CLASS, isFallbackOperator } from "./reachability-prisma-origin.js";

/** Whether a reference to the class is the `new` of a client that a const holds. */
export function isHeldClass(reference: astns.Identifier, context: OriginContext): boolean {
  const { ast } = context.compiler;
  const parent = reference.parent;
  if (ast.isNewExpression(parent)) return parent.expression === reference && isHeldClient(parent, context);
  return isShapeOfAssertion(parent, ast);
}

/**
 * Whether a type reference sits only in the shape a value is asserted to have, as in `globalThis as unknown as { prisma?:
 * PrismaClient }`, the way a client is kept across hot reloads. It hands no client to anything. A type a parameter, a property
 * or a variable is declared with does: the client it names comes from somewhere else.
 */
function isShapeOfAssertion(reference: astns.Node, ast: typeof astns): boolean {
  if (!ast.isTypeReferenceNode(reference)) return false;
  let node: astns.Node = reference.parent;
  while (ast.isPropertySignatureDeclaration(node) || ast.isTypeLiteralNode(node) || ast.isParenthesizedTypeNode(node)) node = node.parent;
  return ast.isAsExpression(node) || ast.isSatisfiesExpression(node);
}

/** `ns.PrismaClient` is the class, so only a held `new` of it is searchable; any other member of the namespace is not a client. */
export function isNamespaceUseSearchable(reference: astns.Identifier, context: OriginContext): boolean {
  const { ast } = context.compiler;
  const parent = reference.parent;
  if (!ast.isPropertyAccessExpression(parent) || parent.expression !== reference) return false;
  if (parent.name.text !== PRISMA_CLIENT_CLASS) return true;
  return ast.isNewExpression(parent.parent) && parent.parent.expression === parent && isHeldClient(parent.parent, context);
}

/** Whether the value of a `new` is held by a const, possibly as the fallback of `held ?? new …` or `held || new …`. */
function isHeldClient(creation: astns.NewExpression, context: OriginContext): boolean {
  const { ast } = context.compiler;
  let value: astns.Node = creation;
  for (;;) {
    const parent: astns.Node = value.parent;
    if (ast.isParenthesizedExpression(parent) || ast.isAsExpression(parent) || ast.isSatisfiesExpression(parent) || ast.isNonNullExpression(parent)) value = parent;
    else if (ast.isBinaryExpression(parent) && parent.right === value && isFallbackOperator(parent.operatorToken.kind, ast)) value = parent;
    else return ast.isVariableDeclaration(parent) && parent.initializer === value && (parent.parent.flags & ast.NodeFlags.Const) !== 0;
  }
}
