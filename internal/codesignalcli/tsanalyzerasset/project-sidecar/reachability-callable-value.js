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
/** Whether a value typed as an array or tuple holds elements whose type is callable. The element type is read through the number
 * index, because an array-like value need not be a type reference, and the checker's getTypeArguments panics on one that is
 * not; it is asked only of an array or a tuple. */
export function arrayLikeHoldsCallable(expression, project, compiler) {
    const type = project.checker.getTypeAtLocation(expression);
    if (type === undefined)
        return false;
    if (project.checker.isArrayType(type) || project.checker.isTupleType(type)) {
        return project.checker.getTypeArguments(type).some((element) => typeHoldsCallable(element, project, compiler));
    }
    if (!project.checker.isArrayLikeType(type))
        return false;
    const numberIndex = project.checker.getIndexInfosOfType(type).find((info) => (info.keyType.flags & compiler.typeFlags.NumberLike) !== 0);
    return numberIndex !== undefined && typeHoldsCallable(numberIndex.valueType, project, compiler);
}
function typeHoldsCallable(type, project, compiler) {
    if ((type.flags & compiler.typeFlags.Any) !== 0)
        return false;
    if (project.checker.getSignaturesOfType(type, compiler.signatureKind.Call).length > 0)
        return true;
    return (type.flags & compiler.typeFlags.Union) !== 0 && type.getTypes().some((member) => typeHoldsCallable(member, project, compiler));
}
export function hasCallSignature(expression, project, compiler) {
    const type = project.checker.getTypeAtLocation(expression);
    if (type === undefined || (type.flags & compiler.typeFlags.Any) !== 0)
        return false;
    return project.checker.getSignaturesOfType(type, compiler.signatureKind.Call).length > 0;
}
//# sourceMappingURL=reachability-callable-value.js.map