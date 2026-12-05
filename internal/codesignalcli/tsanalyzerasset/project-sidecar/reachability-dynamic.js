export function isDynamicImport(node, ast) {
    return ast.isCallExpression(node) && node.expression.kind === ast.SyntaxKind.ImportKeyword;
}
/** The first dynamic import() call in node, itself included. */
export function firstDynamicImport(node, ast) {
    if (isDynamicImport(node, ast))
        return node;
    let found;
    node.forEachChild((child) => {
        found ??= firstDynamicImport(child, ast);
    });
    return found;
}
export function containsDynamicImport(node, ast) {
    if (isDynamicImport(node, ast))
        return true;
    let found = false;
    node.forEachChild((child) => {
        if (!found)
            found = containsDynamicImport(child, ast);
    });
    return found;
}
//# sourceMappingURL=reachability-dynamic.js.map