import { enclosingImportDeclaration, leftmostIdentifier } from "./reachability-gaps.js";
import { resolveTarget } from "./edges-resolve.js";
import { isBareSpecifier, isDependencySpecifier } from "./reachability-dependency.js";
import { RESOLUTION_SNAPSHOT } from "./protocol.js";
/**
 * A call whose callee is imported from a package is middleware this search has no business entering, and a call to a
 * function declared in the project is not. A call is to a package only when its specifier is positively one: a Node
 * built-in, or a dependency that a package.json governing the file lists. An import that is neither is first-party code
 * whose location was not resolved (a path alias with no `paths`, say), and a dependency that resolves to first-party source
 * is that source, so both are handled as a relative import is.
 */
export function isCallToPackage(call, project, snapshot, compiler) {
    const imported = importedFrom(call, project, compiler.ast);
    if (imported === undefined || !isBareSpecifier(imported.specifier))
        return false;
    if (resolvesToFirstPartySource(imported, project, snapshot, compiler.ast))
        return false;
    return isDependencySpecifier(imported.specifier, imported.fromVirtualPath, snapshot);
}
function importedFrom(call, project, ast) {
    const binding = leftmostIdentifier(call.expression, ast);
    const declaration = binding && project.checker.getSymbolAtLocation(binding)?.declarations?.[0]?.resolve(project);
    if (declaration === undefined)
        return undefined;
    const importDeclaration = enclosingImportDeclaration(declaration, ast);
    if (importDeclaration !== undefined) {
        return ast.isStringLiteral(importDeclaration.moduleSpecifier)
            ? { specifier: importDeclaration.moduleSpecifier.text, fromVirtualPath: importDeclaration.getSourceFile().path, declaration: importDeclaration }
            : undefined;
    }
    return requiredFrom(declaration, ast);
}
function requiredFrom(declaration, ast) {
    const variable = enclosingVariableDeclaration(declaration, ast);
    const initializer = variable?.initializer;
    if (variable === undefined || initializer === undefined || !ast.isCallExpression(initializer) || !ast.isIdentifier(initializer.expression) || initializer.expression.text !== "require")
        return undefined;
    const specifier = initializer.arguments[0];
    return specifier !== undefined && ast.isStringLiteral(specifier) ? { specifier: specifier.text, fromVirtualPath: variable.getSourceFile().path } : undefined;
}
function enclosingVariableDeclaration(node, ast) {
    let current = node;
    while (current !== undefined && !ast.isSourceFile(current)) {
        if (ast.isVariableDeclaration(current))
            return current;
        current = current.parent;
    }
    return undefined;
}
/**
 * A dependency whose declarations the snapshot holds only as `.d.ts` files is still a package. One that resolves to source
 * in the snapshot, a workspace package or a path alias, is the project's own code.
 */
function resolvesToFirstPartySource(imported, project, snapshot, ast) {
    const { declaration } = imported;
    if (declaration === undefined || !ast.isStringLiteral(declaration.moduleSpecifier))
        return false;
    const target = resolveTarget(project, declaration.moduleSpecifier, imported.specifier, snapshot, imported.fromVirtualPath, true);
    return target.resolution === RESOLUTION_SNAPSHOT && !/\.d\.[cm]?ts$/.test(target.to);
}
//# sourceMappingURL=reachability-package-call.js.map