import { siteOf } from "./reachability-accumulator.js";
import { containsDynamicImport } from "./reachability-dynamic.js";
import { GAP_DYNAMIC_IMPORT, GAP_UNRESOLVED_HANDLER } from "./reachability-registry.js";
import { recordUnfollowedImportsInSearchedCode, UNESTABLISHED_ONLY } from "./reachability-searched-imports.js";
import { walkSourceForReachability } from "./reachability-walk.js";
/**
 * Enters one handler node a registration hands the search: walks the function it names, or records why it could not. It says
 * the id of the source it entered, or undefined when it did not enter one.
 */
export function enterHandler(handler, sf, project, snapshot, acc, compiler) {
    const fn = resolveHandlerFunction(handler, project, compiler);
    if (fn) {
        const sourceId = functionSourceId(fn, snapshot);
        if (sourceId && acc.noteSource(sourceId)) {
            walkSourceForReachability(fn, sourceId, acc, snapshot, project, compiler);
        }
        if (sourceId && recordUnfollowedImportsInSearchedCode([sf, fn.getSourceFile()], project, snapshot, acc, compiler)) {
            acc.recordUncleanSource(sourceId);
        }
        return sourceId;
    }
    recordUnfollowedImportsInSearchedCode([sf], project, snapshot, acc, compiler, UNESTABLISHED_ONLY);
    if (containsDynamicImport(handler, compiler.ast)) {
        acc.recordGap(GAP_DYNAMIC_IMPORT, `route handler is resolved through a dynamic import, so it cannot be statically added as a reachability source (at ${siteOf(handler, sf, snapshot)})`, handler, sf, snapshot);
        return undefined;
    }
    acc.recordGap(GAP_UNRESOLVED_HANDLER, `route handler did not resolve to a locally declared named function (e.g. an inline arrow/function expression, or a handler bound through something other than a direct or re-exported function declaration), so it cannot be statically added as a reachability source (at ${siteOf(handler, sf, snapshot)})`, handler, sf, snapshot);
    return undefined;
}
/**
 * Resolves handlerArg to the FunctionDeclaration it names, following one
 * alias hop via Checker.getAliasedSymbol when the identifier's symbol
 * itself is an alias (e.g. `import { h } from "./handlers"` -- the
 * identifier's own declaration is the ImportSpecifier, not the function).
 * An overload set or an ambient declaration resolves to the declaration that
 * holds a body, and to nothing when none does.
 */
function resolveHandlerFunction(handlerArg, project, compiler) {
    const { ast, symbolFlags } = compiler;
    const symbol = compiler.ast.isIdentifier(handlerArg) ? project.checker.getSymbolAtLocation(handlerArg) : undefined;
    if (!symbol)
        return undefined;
    const resolvedSymbol = (symbol.flags & symbolFlags.Alias) !== 0 ? project.checker.getAliasedSymbol(symbol) : symbol;
    for (const declaration of resolvedSymbol.declarations ?? []) {
        const declNode = declaration.resolve(project);
        if (declNode && ast.isFunctionDeclaration(declNode) && declNode.name && declNode.body)
            return declNode;
    }
    return undefined;
}
function functionSourceId(fn, snapshot) {
    if (!fn.name)
        return undefined;
    const repoPath = snapshot.toRepoPath(fn.getSourceFile().path);
    if (repoPath === undefined)
        return undefined;
    return `file:${repoPath}#${fn.name.text}`;
}
//# sourceMappingURL=reachability-handler-entry.js.map