/** Whether the statement holding specifier may bind one of names: an import or re-export that names one, or whose bindings
 * cannot be read from its syntax (a default or namespace import, export *, a require). */
export function mayBindRequiredExport(specifier, names, ast) {
    const statement = specifier.parent;
    if (ast.isImportDeclaration(statement)) {
        const clause = statement.importClause;
        if (!clause)
            return false;
        if (clause.name || !clause.namedBindings || !ast.isNamedImports(clause.namedBindings))
            return true;
        return clause.namedBindings.elements.some((element) => names.includes((element.propertyName ?? element.name).text));
    }
    if (ast.isExportDeclaration(statement)) {
        if (!statement.exportClause || !ast.isNamedExports(statement.exportClause))
            return true;
        return statement.exportClause.elements.some((element) => names.includes((element.propertyName ?? element.name).text));
    }
    return true;
}
//# sourceMappingURL=reachability-required-export-bindings.js.map