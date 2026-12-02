/** The properties of a route-options object that hold code a request runs: Fastify's handler and its lifecycle hooks. */
const ROUTE_OPTION_HANDLERS = new Set([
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
]);
/**
 * The nodes in a route-options object that hold a handler or a hook: each property named like one, with an array value read as
 * its elements. Empty when the object names none, as an HTTP client's config does not.
 */
export function routeOptionHandlers(options, compiler) {
    const holders = [];
    for (const property of options.properties) {
        const holder = handlerHolder(property, compiler);
        if (holder === undefined)
            continue;
        holders.push(...(compiler.ast.isArrayLiteralExpression(holder) ? holder.elements : [holder]));
    }
    return holders;
}
function handlerHolder(property, compiler) {
    const { ast } = compiler;
    if (ast.isSpreadAssignment(property) || !ast.isIdentifier(property.name) || !ROUTE_OPTION_HANDLERS.has(property.name.text))
        return undefined;
    return ast.isPropertyAssignment(property) ? property.initializer : property;
}
//# sourceMappingURL=reachability-route-options.js.map