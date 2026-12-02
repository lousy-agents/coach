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
 * The nodes in a route-options object that hold a handler or a hook: each property named like one that the declared parameter can
 * take (`handler` is always one), with an array value read as its elements. A spread is a node too, because what it spreads in
 * cannot be read: when the object holds a handler or a hook, or when the declared parameter can take one. Empty when the object
 * names none and the parameter takes none, as an HTTP client's config does.
 */
export function routeOptionHandlers(options, compiler, accepts) {
    const holders = [];
    const spreads = [];
    for (const property of options.properties) {
        if (compiler.ast.isSpreadAssignment(property))
            spreads.push(property);
        const holder = handlerHolder(property, compiler, accepts);
        if (holder !== undefined)
            holders.push(...(compiler.ast.isArrayLiteralExpression(holder) ? holder.elements : [holder]));
    }
    if (holders.length > 0)
        return [...holders, ...spreads];
    return accepts.takesAnyHandlerOrHook ? spreads : [];
}
function propertyNameText(property, compiler) {
    const { ast } = compiler;
    if (ast.isSpreadAssignment(property))
        return undefined;
    return ast.isIdentifier(property.name) || ast.isStringLiteral(property.name) ? property.name.text : undefined;
}
function handlerHolder(property, compiler, accepts) {
    const name = propertyNameText(property, compiler);
    if (name === undefined || !ROUTE_OPTION_HANDLERS.has(name) || (name !== "handler" && !accepts.takes(name)))
        return undefined;
    return compiler.ast.isPropertyAssignment(property) ? property.initializer : property;
}
//# sourceMappingURL=reachability-route-options.js.map