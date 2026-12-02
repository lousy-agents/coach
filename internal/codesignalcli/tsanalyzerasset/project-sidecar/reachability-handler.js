/**
 * Resolves handlerArg to the function whose body is searched: an inline
 * arrow or function expression, or a method written in an options object, is the handler itself; an identifier
 * resolves to the FunctionDeclaration it names, following one alias hop via
 * Checker.getAliasedSymbol when the identifier's symbol itself is an alias
 * (e.g. `import { h } from "./handlers"` -- the identifier's own
 * declaration is the ImportSpecifier, not the function).
 */
export function resolveHandlerFunction(handlerArg, project, compiler) {
    const { ast, symbolFlags } = compiler;
    if (ast.isArrowFunction(handlerArg) || ast.isFunctionExpression(handlerArg) || ast.isMethodDeclaration(handlerArg))
        return handlerArg;
    if (!ast.isIdentifier(handlerArg))
        return undefined;
    const symbol = project.checker.getSymbolAtLocation(handlerArg);
    if (!symbol)
        return undefined;
    const resolvedSymbol = (symbol.flags & symbolFlags.Alias) !== 0 ? project.checker.getAliasedSymbol(symbol) : symbol;
    const declNode = resolvedSymbol.declarations?.[0]?.resolve(project);
    return declNode && ast.isFunctionDeclaration(declNode) && declNode.name ? declNode : undefined;
}
/**
 * A named handler is identified by its name. An inline handler has none, so
 * it is identified by the registration it sits in -- method and route, plus
 * its position among inline handlers registered for the same route in the
 * file, which keeps them apart without tying the id to a line number. Both
 * keep the "file:<repo path>#<name>" shape the Go side parses.
 */
export function handlerSourceId(fn, registration, snapshot, acc, ast) {
    const repoPath = snapshot.toRepoPath(fn.getSourceFile().path);
    if (repoPath === undefined)
        return undefined;
    if (ast.isFunctionDeclaration(fn) && fn.name)
        return `file:${repoPath}#${fn.name.text}`;
    const label = inlineRegistrationLabel(registration);
    const ordinal = acc.nextInlineHandlerOrdinal(repoPath, label);
    return `file:${repoPath}#${label}${ordinal === 1 ? "" : ` (${ordinal})`}`;
}
function inlineRegistrationLabel(registration) {
    return `${registration.callee.name.text} ${registration.route}`.trimEnd();
}
//# sourceMappingURL=reachability-handler.js.map