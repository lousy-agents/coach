import { ROUTE_REGISTRATION_METHODS } from "./reachability-registry.js";
/**
 * How a route is registered. `<receiver>.<verb>(path, ...handlers)` and `<receiver>.route(path).<verb>(...handlers)`,
 * where more verbs may follow the first, are registrations when the path is a literal, or the receiver is known to be
 * Express, whatever the path expression is. `<express receiver>.use(...)` takes an optional path and then handlers.
 * `<receiver>.route({ ...options })` carries its handler in the options.
 */
export function registrationShape(call, ast, sf, judge) {
    if (!ast.isPropertyAccessExpression(call.expression) || !ast.isIdentifier(call.expression.name))
        return undefined;
    const callee = call.expression;
    const method = callee.name.text;
    if (method === "use")
        return useShape(call, callee, ast, sf, judge);
    if (method === "route")
        return optionsRouteShape(call, callee, ast, sf);
    if (!ROUTE_REGISTRATION_METHODS.has(method))
        return undefined;
    const first = call.arguments[0];
    if (call.arguments.length >= 2 && (isLiteralPath(first, ast) || judge.isExpress(callee.expression))) {
        return { callee, route: pathLabel(first, ast, sf), firstHandler: 1 };
    }
    const route = chainedRoute(callee.expression, ast, sf, judge);
    return route === undefined || call.arguments.length === 0 ? undefined : { callee, route, firstHandler: 0 };
}
function useShape(call, callee, ast, sf, judge) {
    if (call.arguments.length === 0 || !judge.isExpress(callee.expression))
        return undefined;
    const first = call.arguments[0];
    const hasPath = isLiteralPath(first, ast) || ast.isRegularExpressionLiteral(first) || ast.isArrayLiteralExpression(first) || judge.isStringTyped(first);
    return hasPath ? { callee, route: pathLabel(first, ast, sf), firstHandler: 1 } : { callee, route: "", firstHandler: 0 };
}
function optionsRouteShape(call, callee, ast, sf) {
    const options = call.arguments[0];
    if (call.arguments.length !== 1 || !ast.isObjectLiteralExpression(options))
        return undefined;
    return { callee, route: optionsUrl(options, ast), firstHandler: 0 };
}
function optionsUrl(options, ast) {
    for (const member of options.properties) {
        if (ast.isPropertyAssignment(member) && ast.isIdentifier(member.name) && member.name.text === "url" && isLiteralPath(member.initializer, ast)) {
            return member.initializer.text;
        }
    }
    return "";
}
function chainedRoute(receiver, ast, sf, judge) {
    let current = receiver;
    while (ast.isCallExpression(current) && ast.isPropertyAccessExpression(current.expression)) {
        const callee = current.expression;
        if (!ast.isIdentifier(callee.name))
            return undefined;
        if (callee.name.text === "route") {
            const path = current.arguments[0];
            const named = current.arguments.length > 0 && (isLiteralPath(path, ast) || judge.isExpress(callee.expression));
            return named ? pathLabel(path, ast, sf) : undefined;
        }
        if (!ROUTE_REGISTRATION_METHODS.has(callee.name.text))
            return undefined;
        current = callee.expression;
    }
    return undefined;
}
function isLiteralPath(node, ast) {
    return node !== undefined && (ast.isStringLiteral(node) || ast.isNoSubstitutionTemplateLiteral(node));
}
function pathLabel(node, ast, sf) {
    if (isLiteralPath(node, ast))
        return node.text;
    return sf.text.slice(node.getStart(sf), node.end).replace(/\s+/g, " ").trim();
}
//# sourceMappingURL=reachability-registration.js.map