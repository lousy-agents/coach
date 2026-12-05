import { isHandlerLike } from "./reachability-handler-like.js";
import { isRoutePath } from "./reachability-route-path.js";
/**
 * A use call is a registration when it has a route path and a handler, as before, or when it hands the framework a function. It
 * leaves a handler unread by the same definition as any registration (see isHandlerLike), with one difference in what a name is:
 * here a name is a handler when it resolves to a function with a body in the code under analysis, not when its type is callable,
 * because Express's router type is callable and a router held in a name is not a function the search could have entered. A call
 * whose callee is not positively package code is unread, so a first-party factory is; a call to a dependency or a Node built-in
 * is middleware it has no business entering.
 */
export function classifyUseCall(call, project, snapshot, compiler) {
    const { ast } = compiler;
    const callee = call.expression;
    if (!ast.isPropertyAccessExpression(callee) || !ast.isIdentifier(callee.name) || callee.name.text !== "use")
        return undefined;
    const hasPath = call.arguments.length >= 1 && isRoutePath(call.arguments[0], ast);
    const handlers = hasPath ? call.arguments.slice(1) : call.arguments;
    const leavesUnread = handlers.some((handler) => isHandlerLike(handler, project, snapshot, compiler, (name) => isFunctionHandler(name, project, compiler)));
    if (hasPath && call.arguments.length >= 2)
        return { handlersLeftUnread: leavesUnread };
    return leavesUnread ? { handlersLeftUnread: true } : undefined;
}
/** A name that resolves to a function with a body in the code under analysis. */
function isFunctionHandler(handler, project, compiler) {
    const { ast, symbolFlags } = compiler;
    if (!ast.isIdentifier(handler))
        return false;
    const symbol = project.checker.getSymbolAtLocation(handler);
    if (!symbol)
        return false;
    const resolved = (symbol.flags & symbolFlags.Alias) !== 0 ? project.checker.getAliasedSymbol(symbol) : symbol;
    return (resolved.declarations ?? []).some((declaration) => {
        const node = declaration.resolve(project);
        if (node === undefined)
            return false;
        if (ast.isFunctionDeclaration(node))
            return node.body !== undefined;
        return ast.isVariableDeclaration(node) && node.initializer !== undefined && (ast.isArrowFunction(node.initializer) || ast.isFunctionExpression(node.initializer));
    });
}
//# sourceMappingURL=reachability-use-call.js.map