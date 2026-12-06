import { resolveTarget } from "./edges-resolve.js";
import { isEstablishedPackage } from "./established-packages.js";
import { RESOLUTION_SNAPSHOT } from "./protocol.js";
import { isTypeOnlyExportDeclaration, isTypeOnlyImportClause } from "./type-only.js";
import { toVirtualPath } from "./vfs.js";
export function staticImportOf(node, sf, project, snapshot, ast) {
    const specifier = staticModuleSpecifier(node, ast);
    if (!specifier)
        return {};
    const target = resolveTarget(project, specifier, specifier.text, snapshot, sf.path, true);
    if (target.resolution === RESOLUTION_SNAPSHOT) {
        return { file: project.program.getSourceFile(toVirtualPath(target.to.slice("file:".length))) };
    }
    const importerRepoPath = snapshot.toRepoPath(sf.path);
    const established = importerRepoPath === undefined || isEstablishedPackage(specifier.text, importerRepoPath, snapshot.declaredDependencies);
    return established || carriesNoValue(node, ast) ? {} : { unestablished: specifier };
}
/** An import or re-export marked type-only is erased, so it loads nothing at run time. */
function carriesNoValue(node, ast) {
    if (ast.isImportDeclaration(node))
        return isTypeOnlyImportClause(node.importClause, ast);
    if (ast.isExportDeclaration(node))
        return isTypeOnlyExportDeclaration(node, ast);
    return ast.isImportEqualsDeclaration(node) && node.isTypeOnly;
}
/** The module specifier of an import or export declaration, of an `import x = require(...)`, or of a `require("...")` call
 * with one string literal argument. A require of any other value is not followed. */
function staticModuleSpecifier(node, ast) {
    let specifier;
    if (ast.isImportDeclaration(node) || ast.isExportDeclaration(node))
        specifier = node.moduleSpecifier;
    else if (ast.isImportEqualsDeclaration(node) && ast.isExternalModuleReference(node.moduleReference))
        specifier = node.moduleReference.expression;
    else if (isLiteralRequire(node, ast))
        specifier = node.arguments[0];
    return specifier && ast.isStringLiteral(specifier) ? specifier : undefined;
}
function isLiteralRequire(node, ast) {
    return ast.isCallExpression(node) && ast.isIdentifier(node.expression) && node.expression.text === "require" && node.arguments.length === 1;
}
//# sourceMappingURL=reachability-static-imports.js.map