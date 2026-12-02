import { containsDynamicImport } from "./reachability-dynamic.js";
import { isHandlerArgument, receiverHasMethod } from "./reachability-handler-like.js";
import { registrationHandlers } from "./reachability-registration-handlers.js";
import { GAP_DYNAMIC_IMPORT, GAP_UNRESOLVED_HANDLER, ROUTE_REGISTRATION_METHODS } from "./reachability-registry.js";
import { walkSourceForReachability } from "./reachability-walk.js";
export function isRouteRegistrationCall(call, project, compiler) {
    const { ast } = compiler;
    if (!ast.isPropertyAccessExpression(call.expression))
        return false;
    const callee = call.expression;
    if (!ast.isIdentifier(callee.name) || !ROUTE_REGISTRATION_METHODS.has(callee.name.text))
        return false;
    if (call.arguments.length < 2 || !isRoutePath(call.arguments[0], ast))
        return false;
    return receiverHasMethod(callee, project) && call.arguments.some((_, index) => index > 0 && isHandlerArgument(call, index, project, compiler));
}
/** A route path is a string or template literal that starts with "/" or is "*": a cache's get("key", fn) is not a registration. */
function isRoutePath(argument, ast) {
    const text = routePathText(argument, ast);
    return text !== undefined && (text.startsWith("/") || text === "*");
}
/** The text a path literal starts with: a string, a template without substitutions, or the head of a template with them. */
function routePathText(argument, ast) {
    if (ast.isStringLiteral(argument) || ast.isNoSubstitutionTemplateLiteral(argument))
        return argument.text;
    return ast.isTemplateExpression(argument) ? argument.head.text : undefined;
}
export function processRouteRegistration(call, sf, project, snapshot, acc, compiler) {
    for (const handler of registrationHandlers(call, project, compiler)) {
        processHandler(handler, sf, project, snapshot, acc, compiler);
    }
}
function processHandler(handler, sf, project, snapshot, acc, compiler) {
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
//# sourceMappingURL=reachability-routes.js.map