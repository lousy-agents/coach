import { resolveTarget } from "./edges-resolve.js";
import { RESOLUTION_SNAPSHOT } from "./protocol.js";
import { isDynamicImport } from "./reachability-dynamic.js";
import { GAP_DYNAMIC_IMPORT } from "./reachability-registry.js";
import { toVirtualPath } from "./vfs.js";
export const DYNAMIC_IMPORT_IN_SEARCHED_CODE = "a dynamic import() in the code searched for a route handler loads a module the search does not follow, so that handler's search is incomplete";
/**
 * Records the dynamic-import gap at every import() in the first-party code searched for a handler: the file that registers it,
 * the file that declares it, and every first-party module those import statically, transitively. Where the imported value goes
 * is not tracked, so an import() whose result reaches the handler through any holder, cast or member is counted.
 */
export function recordDynamicImportsInSearchedCode(files, project, snapshot, acc, compiler) {
    const pending = [...files];
    for (let sf = pending.pop(); sf !== undefined; sf = pending.pop()) {
        if (!acc.noteSearchedFile(sf.path))
            continue;
        const file = sf;
        const visit = (node) => {
            if (isDynamicImport(node, compiler.ast))
                acc.recordGap(GAP_DYNAMIC_IMPORT, DYNAMIC_IMPORT_IN_SEARCHED_CODE, node, file, snapshot);
            const imported = staticallyImportedFile(node, file, project, snapshot, compiler.ast);
            if (imported)
                pending.push(imported);
            node.forEachChild(visit);
        };
        visit(sf);
    }
}
function staticallyImportedFile(node, sf, project, snapshot, ast) {
    const specifier = staticModuleSpecifier(node, ast);
    if (!specifier)
        return undefined;
    const target = resolveTarget(project, specifier, specifier.text, snapshot, sf.path, true);
    if (target.resolution !== RESOLUTION_SNAPSHOT)
        return undefined;
    return project.program.getSourceFile(toVirtualPath(target.to.slice("file:".length)));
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
//# sourceMappingURL=reachability-searched-imports.js.map