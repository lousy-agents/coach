import { enclosingImportDeclaration } from "./reachability-gaps.js";
import { destructuredRequire, requiredWhole } from "./reachability-require-binding.js";
/**
 * What a declaration binds from another module, or "local" for an `export { name }` of a binding in the same file, or undefined
 * when the declaration is not an import, a re-export or a `require` of a string literal. A type-only import binds no value, so
 * it is left out unless includeTypeOnly asks for every binding the file takes from a module.
 */
export function moduleBindingOf(declaration, ast, includeTypeOnly = false) {
    const binding = bindingOf(declaration, ast);
    if (binding === undefined || binding === "local")
        return binding;
    return binding.typeOnly && !includeTypeOnly ? undefined : binding.binding;
}
function bindingOf(declaration, ast) {
    if (ast.isImportSpecifier(declaration))
        return importBinding(declaration, declaration.isTypeOnly, exportedName(declaration), ast);
    if (ast.isImportClause(declaration))
        return declaration.name === undefined ? undefined : importBinding(declaration, false, "default", ast);
    if (ast.isNamespaceImport(declaration))
        return importBinding(declaration, false, "*", ast);
    if (ast.isImportEqualsDeclaration(declaration))
        return importEqualsBinding(declaration, ast);
    if (ast.isExportSpecifier(declaration))
        return exportBinding(declaration, ast);
    const required = ast.isBindingElement(declaration) ? destructuredRequire(declaration, ast) : requiredWhole(declaration, ast);
    return required === undefined ? undefined : { binding: required, typeOnly: false };
}
function exportedName(specifier) {
    return (specifier.propertyName ?? specifier.name).text;
}
function importBinding(node, typeOnly, exported, ast) {
    const declaration = enclosingImportDeclaration(node, ast);
    if (declaration === undefined || !ast.isStringLiteral(declaration.moduleSpecifier))
        return undefined;
    const clauseTypeOnly = declaration.importClause?.phaseModifier === ast.SyntaxKind.TypeKeyword;
    return { binding: { module: declaration.moduleSpecifier, exported, reexport: false }, typeOnly: typeOnly || clauseTypeOnly };
}
function importEqualsBinding(declaration, ast) {
    const reference = declaration.moduleReference;
    if (!ast.isExternalModuleReference(reference) || !ast.isStringLiteral(reference.expression))
        return undefined;
    return { binding: { module: reference.expression, exported: "=", reexport: false }, typeOnly: declaration.isTypeOnly };
}
function exportBinding(specifier, ast) {
    const declaration = specifier.parent.parent;
    if (!ast.isExportDeclaration(declaration))
        return undefined;
    if (declaration.moduleSpecifier === undefined)
        return specifier.isTypeOnly || declaration.isTypeOnly ? undefined : "local";
    if (!ast.isStringLiteral(declaration.moduleSpecifier))
        return undefined;
    return { binding: { module: declaration.moduleSpecifier, exported: exportedName(specifier), reexport: true }, typeOnly: specifier.isTypeOnly || declaration.isTypeOnly };
}
//# sourceMappingURL=reachability-module-binding.js.map