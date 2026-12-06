/** The operand behind parentheses, `as`, `satisfies`, `<T>` and `!`, which change the type a reader sees and not the value. */
export function withoutWrappers(expression, compiler) {
    const { ast } = compiler;
    let current = expression;
    while (ast.isParenthesizedExpression(current) ||
        ast.isAsExpression(current) ||
        ast.isSatisfiesExpression(current) ||
        ast.isTypeAssertion(current) ||
        ast.isNonNullExpression(current)) {
        current = current.expression;
    }
    return current;
}
/** The array literal an expression is, or a const name was declared with. The checker types such a name as a union the native API
 * cannot take apart, so its declaration is the only place its elements can be read. */
export function arrayLiteralBehind(expression, project, compiler) {
    const { ast } = compiler;
    if (ast.isArrayLiteralExpression(expression))
        return expression;
    if (!ast.isIdentifier(expression))
        return undefined;
    const declaration = project.checker.getSymbolAtLocation(expression)?.declarations?.[0]?.resolve(project);
    const initializer = declaration !== undefined && ast.isVariableDeclaration(declaration) ? declaration.initializer : undefined;
    return initializer !== undefined && ast.isArrayLiteralExpression(initializer) ? initializer : undefined;
}
/** Whether a name was declared with a type written out, which says what it holds where its initializer does not. */
export function declaredWithType(expression, project, compiler) {
    const { ast } = compiler;
    if (!ast.isIdentifier(expression))
        return false;
    const declaration = project.checker.getSymbolAtLocation(expression)?.declarations?.[0]?.resolve(project);
    return declaration !== undefined && ast.isVariableDeclaration(declaration) && declaration.type !== undefined;
}
/** How deep the readers follow names, elements and union members before they stop reading and say the value is unread. */
export const HANDLER_DEPTH_BOUND = 16;
//# sourceMappingURL=reachability-callable-value.js.map