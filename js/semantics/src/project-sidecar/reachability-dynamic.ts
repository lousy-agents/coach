import type * as astns from "typescript/unstable/ast";

export function isDynamicImport(node: astns.Node, ast: typeof astns): node is astns.CallExpression {
  return ast.isCallExpression(node) && node.expression.kind === ast.SyntaxKind.ImportKeyword;
}

/** The first dynamic import() call in node, itself included. */
export function firstDynamicImport(node: astns.Node, ast: typeof astns): astns.CallExpression | undefined {
  if (isDynamicImport(node, ast)) return node;
  let found: astns.CallExpression | undefined;
  node.forEachChild((child) => {
    found ??= firstDynamicImport(child, ast);
  });
  return found;
}

export function containsDynamicImport(node: astns.Node, ast: typeof astns): boolean {
  if (isDynamicImport(node, ast)) return true;
  let found = false;
  node.forEachChild((child) => {
    if (!found) found = containsDynamicImport(child, ast);
  });
  return found;
}
