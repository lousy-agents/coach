import { FRAMEWORK_TYPES_UNAVAILABLE, REACHABILITY_FRAMEWORK_PACKAGES } from "./reachability-registry.js";
/**
 * Raises one FRAMEWORK_TYPES_UNAVAILABLE diagnostic per registry framework package that sf imports without its types
 * resolving. Route and sink recognition both read the checker's types, so without them the search sees no route and no
 * sink and would otherwise report nothing at all.
 */
export function recordUnavailableFrameworkTypes(sf, project, snapshot, acc, compiler) {
    for (const statement of sf.statements) {
        const specifier = importedModuleSpecifier(statement, compiler.ast);
        if (!specifier)
            continue;
        const framework = registryFrameworkOf(specifier.text);
        if (!framework)
            continue;
        if (moduleTypesResolved(specifier, project))
            continue;
        acc.recordPackageGap(FRAMEWORK_TYPES_UNAVAILABLE, `types for ${framework.packageName} were not available to the scan; ${framework.unsearched}`, framework.packageName, sf, snapshot);
    }
}
export function importedModuleSpecifier(statement, ast) {
    if (ast.isImportDeclaration(statement) && ast.isStringLiteral(statement.moduleSpecifier)) {
        return statement.moduleSpecifier;
    }
    if (ast.isImportEqualsDeclaration(statement) &&
        ast.isExternalModuleReference(statement.moduleReference) &&
        ast.isStringLiteral(statement.moduleReference.expression)) {
        return statement.moduleReference.expression;
    }
    return undefined;
}
export function registryFrameworkOf(specifier) {
    return REACHABILITY_FRAMEWORK_PACKAGES.find((framework) => specifier === framework.packageName || specifier.startsWith(`${framework.packageName}/`));
}
function moduleTypesResolved(specifier, project) {
    const moduleSymbol = project.checker.getSymbolAtLocation(specifier);
    return (moduleSymbol?.declarations?.length ?? 0) > 0;
}
//# sourceMappingURL=reachability-framework-types.js.map