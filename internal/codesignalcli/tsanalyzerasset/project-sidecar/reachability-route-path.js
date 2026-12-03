/** A route path is any string or template literal, whatever its text says: main keys a registration on the literal alone. */
export function isRoutePath(argument, ast) {
    return ast.isStringLiteral(argument) || ast.isNoSubstitutionTemplateLiteral(argument) || ast.isTemplateExpression(argument);
}
//# sourceMappingURL=reachability-route-path.js.map