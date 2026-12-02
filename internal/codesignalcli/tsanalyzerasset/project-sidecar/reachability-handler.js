/**
 * Resolves a handler node to the function whose body is searched: an inline
 * arrow or function expression is the handler itself; an identifier, or a
 * shorthand route-options property, resolves to the FunctionDeclaration it
 * names, following one alias hop via Checker.getAliasedSymbol when the
 * symbol itself is an alias (e.g. `import { h } from "./handlers"` -- the
 * identifier's own declaration is the ImportSpecifier, not the function).
 */
export function resolveHandlerFunction(handler, project, compiler) {
    const { ast, symbolFlags } = compiler;
    if (ast.isArrowFunction(handler) || ast.isFunctionExpression(handler))
        return handler;
    const symbol = handlerSymbol(handler, project, compiler);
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
/**
 * A named handler is identified by its name. An inline handler has none, so
 * it is identified by the registration it sits in -- method and route, plus
 * its position among inline handlers registered under the same label in the
 * file, which keeps them apart without tying the id to a line number. Both
 * keep the "file:<repo path>#<name>" shape the Go side parses.
 */
export function handlerSourceId(fn, registration, snapshot, acc, ast) {
    const repoPath = snapshot.toRepoPath(fn.getSourceFile().path);
    if (repoPath === undefined)
        return undefined;
    if (ast.isFunctionDeclaration(fn) && fn.name)
        return `file:${repoPath}#${fn.name.text}`;
    const label = inlineRegistrationLabel(registration, ast);
    const ordinal = acc.nextInlineHandlerOrdinal(repoPath, label);
    return `file:${repoPath}#${label}${ordinal === 1 ? "" : ` (${ordinal})`}`;
}
/**
 * The method and the route as written: a string's text, or for a template
 * with a substitution its leading text and a "${…}" marker. Neither depends on
 * where the registration sits.
 */
function inlineRegistrationLabel(registration, ast) {
    const callee = registration.expression;
    return `${callee.name.text} ${routeLabel(registration.arguments[0], ast)}`;
}
function routeLabel(route, ast) {
    if (ast.isTemplateExpression(route))
        return `${route.head.text}\${…}`;
    return route.text;
}
//# sourceMappingURL=reachability-handler.js.map