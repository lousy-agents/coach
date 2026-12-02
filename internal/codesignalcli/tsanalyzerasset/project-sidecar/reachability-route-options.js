/** The properties of a route-options object that hold code a request runs: Fastify's handler and its lifecycle hooks. */
export const ROUTE_OPTION_HANDLERS = new Set([
    "handler",
    "onRequest",
    "preParsing",
    "preValidation",
    "preHandler",
    "preSerialization",
    "onSend",
    "onResponse",
    "onError",
    "onTimeout",
    "onRequestAbort",
    "errorHandler",
]);
/**
 * The nodes in a route-options object that hold a handler or a hook. A `handler` key holding a function is followed, and so is
 * each function-valued hook beside it. Without one, a hook is followed only when another argument decides the call is a route
 * registration and the written parameter type lists the hook itself. Any other property holding a function, and any spread, is a
 * bound: the search did not read it, and says so. An object with neither is plain data and yields nothing.
 */
export function routeOptionHandlers(options, compiler, accepts, holdsFunction, decidedByAnotherArgument) {
    const namesHandler = options.properties.some((property) => propertyNameText(property, compiler) === "handler" && holdsFunction(property));
    const read = [];
    const bounds = [];
    for (const property of options.properties) {
        if (compiler.ast.isSpreadAssignment(property)) {
            bounds.push({ node: property, bound: true });
            continue;
        }
        if (!holdsFunction(property))
            continue;
        const name = propertyNameText(property, compiler);
        const isHook = name !== undefined && ROUTE_OPTION_HANDLERS.has(name);
        if (isHook && (namesHandler || (decidedByAnotherArgument && accepts.lists(name))))
            read.push(...followedNodes(property, compiler).map((node) => ({ node })));
        else
            bounds.push({ node: property, bound: true });
    }
    return [...read, ...bounds];
}
export function propertyNameText(property, compiler) {
    const { ast } = compiler;
    if (ast.isSpreadAssignment(property))
        return undefined;
    return ast.isIdentifier(property.name) || ast.isStringLiteral(property.name) ? property.name.text : undefined;
}
function followedNodes(property, compiler) {
    const holder = compiler.ast.isPropertyAssignment(property) ? property.initializer : property;
    return compiler.ast.isArrayLiteralExpression(holder) ? [...holder.elements] : [holder];
}
//# sourceMappingURL=reachability-route-options.js.map