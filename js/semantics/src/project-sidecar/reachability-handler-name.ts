import type * as astns from "typescript/unstable/ast";

/**
 * The name a handler function is identified by: its own name for the first function declaration of that name in its file, in
 * source order, and the name with " (n)" for the nth. Two handlers named alike in different scopes of one file are then two
 * sources, so the second is searched instead of being skipped as one already seen. A file with one declaration of the name
 * keeps the plain name.
 */
export function handlerName(declaration: astns.FunctionDeclaration, name: string, ast: typeof astns): string {
  const positions: number[] = [];
  const visit = (node: astns.Node): void => {
    if (ast.isFunctionDeclaration(node) && node.name?.text === name) positions.push(node.pos);
    node.forEachChild(visit);
  };
  declaration.getSourceFile().forEachChild(visit);
  const ordinal = positions.sort((a, b) => a - b).indexOf(declaration.pos) + 1;
  return ordinal <= 1 ? name : `${name} (${ordinal})`;
}
