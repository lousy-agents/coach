import { containsDynamicImport } from "./reachability-dynamic.js";
import { GAP_DYNAMIC_IMPORT, GAP_LOCAL_CALL_NOT_FOLLOWED, GAP_UNRESOLVED_HANDLER } from "./reachability-registry.js";
import { walkSourceForReachability } from "./reachability-walk.js";
/** Enters one handler node a registration hands the search: walks the function it names, or records why it could not. */
export function enterHandler(unit, sf, project, snapshot, acc, compiler) {
    const handler = unit.node;
    if (unit.bound) {
        acc.recordGap(GAP_LOCAL_CALL_NOT_FOLLOWED, compiler.ast.isSpreadAssignment(handler)
            ? "route options were not followed: a spread in them cannot be resolved to its properties, so the handlers and hooks it adds were not searched"
            : "route options were not followed: a hook in them is written through a type the search does not read, so it was not searched", handler, sf, snapshot);
        return;
    }
    const fn = resolveHandlerFunction(handler, project, compiler);
    if (fn) {
        const sourceId = functionSourceId(fn, snapshot);
        if (sourceId && acc.noteSource(sourceId)) {
            walkSourceForReachability(fn, sourceId, acc, snapshot, project, compiler);
        }
        return;
    }
    if (containsDynamicImport(handler, compiler.ast)) {
        acc.recordGap(GAP_DYNAMIC_IMPORT, "route handler is resolved through a dynamic import, so it cannot be statically added as a reachability source", handler, sf, snapshot);
        return;
    }
    acc.recordGap(GAP_UNRESOLVED_HANDLER, "route handler did not resolve to a locally declared named function (e.g. an inline arrow/function expression, or a handler bound through something other than a direct or re-exported function declaration), so it cannot be statically added as a reachability source", handler, sf, snapshot);
}
/**
 * Resolves handlerArg to the FunctionDeclaration it names, following one
 * alias hop via Checker.getAliasedSymbol when the identifier's symbol
 * itself is an alias (e.g. `import { h } from "./handlers"` -- the
 * identifier's own declaration is the ImportSpecifier, not the function).
 */
function resolveHandlerFunction(handlerArg, project, compiler) {
    const { ast, symbolFlags } = compiler;
    const symbol = handlerSymbol(handlerArg, project, compiler);
    if (!symbol)
        return undefined;
    const resolvedSymbol = (symbol.flags & symbolFlags.Alias) !== 0 ? project.checker.getAliasedSymbol(symbol) : symbol;
    const declNode = resolvedSymbol.declarations?.[0]?.resolve(project);
    return declNode && ast.isFunctionDeclaration(declNode) && declNode.name ? declNode : undefined;
}
function handlerSymbol(handler, project, compiler) {
    const { ast } = compiler;
    if (ast.isShorthandPropertyAssignment(handler))
        return project.checker.getShorthandAssignmentValueSymbol(handler);
    return ast.isIdentifier(handler) ? project.checker.getSymbolAtLocation(handler) : undefined;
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