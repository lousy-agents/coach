export function isLiteralProperty(property, compiler) {
    const { ast } = compiler;
    if (!ast.isPropertyAssignment(property))
        return false;
    const named = ast.isIdentifier(property.name) || ast.isStringLiteral(property.name) || ast.isNumericLiteral(property.name);
    return named && isLiteralData(property.initializer, compiler);
}
/** Whether an expression is written as data only: a string, a number, a boolean or null, and a list or an object of them. */
export function isLiteralData(value, compiler) {
    const { ast } = compiler;
    if (ast.isStringLiteral(value) || ast.isNoSubstitutionTemplateLiteral(value) || ast.isNumericLiteral(value))
        return true;
    const { SyntaxKind } = ast;
    if (value.kind === SyntaxKind.TrueKeyword || value.kind === SyntaxKind.FalseKeyword || value.kind === SyntaxKind.NullKeyword)
        return true;
    if (ast.isArrayLiteralExpression(value))
        return value.elements.every((element) => isLiteralData(element, compiler));
    return ast.isObjectLiteralExpression(value) && value.properties.every((property) => isLiteralProperty(property, compiler));
}
//# sourceMappingURL=reachability-literal-data.js.map