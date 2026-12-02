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
        if (frameworkTypesResolved(specifier, framework, project, compiler))
            continue;
        acc.recordPackageGap(FRAMEWORK_TYPES_UNAVAILABLE, `types for ${framework.packageName} were not available to the scan (imported by ${snapshot.toRepoPath(sf.path) ?? sf.fileName}); ${framework.unsearched}`, framework.packageName, sf, snapshot);
    }
}
/** The module a top-level statement brings in: an import, an import-equals require, a re-export (`export … from`), or a
 * variable initialised with a CommonJS require. A barrel that re-exports a framework imports it as surely as a file that
 * uses it directly. */
export function importedModuleSpecifier(statement, ast) {
    if ((ast.isImportDeclaration(statement) || ast.isExportDeclaration(statement)) && statement.moduleSpecifier && ast.isStringLiteral(statement.moduleSpecifier)) {
        return statement.moduleSpecifier;
    }
    if (ast.isVariableStatement(statement)) {
        return requiredModule(statement, ast);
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
/** Whether the import's module resolves to declarations, and each export the registry recognises the package through
 * resolves to a declaration of its own. */
export function frameworkTypesResolved(specifier, framework, project, compiler) {
    const moduleSymbol = project.checker.getSymbolAtLocation(specifier);
    if (!moduleSymbol || (moduleSymbol.declarations?.length ?? 0) === 0)
        return false;
    if (framework.requiredExports.length === 0)
        return true;
    const exports = project.checker.getExportsOfModule(moduleSymbol);
    return framework.requiredExports.every((name) => {
        const exported = exports.find((symbol) => symbol.name === name);
        if (!exported)
            return false;
        const resolved = (exported.flags & compiler.symbolFlags.Alias) !== 0 ? project.checker.getAliasedSymbol(exported) : exported;
        return (resolved.declarations?.length ?? 0) > 0;
    });
}
function requiredModule(statement, ast) {
    for (const declaration of statement.declarationList.declarations) {
        const init = declaration.initializer;
        if (init &&
            ast.isCallExpression(init) &&
            ast.isIdentifier(init.expression) &&
            init.expression.text === "require" &&
            init.arguments.length === 1 &&
            ast.isStringLiteral(init.arguments[0])) {
            return init.arguments[0];
        }
    }
    return undefined;
}
//# sourceMappingURL=reachability-framework-types.js.map