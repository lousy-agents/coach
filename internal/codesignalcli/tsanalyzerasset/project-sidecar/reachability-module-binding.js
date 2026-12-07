import { enclosingImportDeclaration } from "./reachability-gaps.js";
/**
 * What a declaration binds from another module, or "local" for an `export { name }` of a binding in the same file, or undefined
 * when the declaration is not an import, a re-export or a `require` of a string literal. A type-only import binds no value.
 */
export function moduleBindingOf(declaration, ast) {
    if (ast.isImportSpecifier(declaration))
        return importBinding(declaration, declaration.isTypeOnly, exportedName(declaration), ast);
    if (ast.isImportClause(declaration))
        return importBinding(declaration, declaration.phaseModifier === ast.SyntaxKind.TypeKeyword, "default", ast);
    if (ast.isNamespaceImport(declaration))
        return importBinding(declaration, false, "*", ast);
    if (ast.isImportEqualsDeclaration(declaration))
        return importEqualsBinding(declaration, ast);
    if (ast.isExportSpecifier(declaration))
        return exportBinding(declaration, ast);
    if (ast.isBindingElement(declaration))
        return destructuredRequire(declaration, ast);
    if (ast.isVariableDeclaration(declaration))
        return requireBinding(declaration.initializer, "=", ast);
    return undefined;
}
function exportedName(specifier) {
    return (specifier.propertyName ?? specifier.name).text;
}
function importBinding(node, typeOnly, exported, ast) {
    const declaration = enclosingImportDeclaration(node, ast);
    const clause = declaration?.importClause;
    const specifierTypeOnly = typeOnly || (clause !== undefined && clause.phaseModifier === ast.SyntaxKind.TypeKeyword);
    if (declaration === undefined || specifierTypeOnly || !ast.isStringLiteral(declaration.moduleSpecifier))
        return undefined;
    return { module: declaration.moduleSpecifier, exported, reexport: false };
}
function importEqualsBinding(declaration, ast) {
    const reference = declaration.moduleReference;
    if (declaration.isTypeOnly || !ast.isExternalModuleReference(reference) || !ast.isStringLiteral(reference.expression))
        return undefined;
    return { module: reference.expression, exported: "=", reexport: false };
}
function exportBinding(specifier, ast) {
    const declaration = specifier.parent.parent;
    if (!ast.isExportDeclaration(declaration) || specifier.isTypeOnly || declaration.isTypeOnly)
        return undefined;
    if (declaration.moduleSpecifier === undefined)
        return "local";
    return ast.isStringLiteral(declaration.moduleSpecifier) ? { module: declaration.moduleSpecifier, exported: exportedName(specifier), reexport: true } : undefined;
}
function destructuredRequire(element, ast) {
    const pattern = element.parent;
    const declaration = pattern.parent;
    if (!ast.isObjectBindingPattern(pattern) || !ast.isVariableDeclaration(declaration) || element.dotDotDotToken !== undefined)
        return undefined;
    const requested = element.propertyName ?? element.name;
    return requested !== undefined && ast.isIdentifier(requested) ? requireBinding(declaration.initializer, requested.text, ast) : undefined;
}
function requireBinding(initializer, exported, ast) {
    if (initializer === undefined || !ast.isCallExpression(initializer) || !ast.isIdentifier(initializer.expression) || initializer.expression.text !== "require")
        return undefined;
    const [module] = initializer.arguments;
    return module !== undefined && initializer.arguments.length === 1 && ast.isStringLiteral(module) ? { module, exported, reexport: false } : undefined;
}
//# sourceMappingURL=reachability-module-binding.js.map