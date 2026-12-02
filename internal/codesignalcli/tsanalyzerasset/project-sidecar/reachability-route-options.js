import { isLiteralData, isLiteralProperty } from "./reachability-literal-data.js";
/** The keys of a route-options object that hold a handler or a hook, Fastify's among them. */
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
 * What the search enters in a route-options object. Only what the object writes decides, never the declared type of the
 * parameter that takes it: a `handler` or hook-named key holding a function, a name, or a list of them is entered, and so is
 * the handler a key holds by name. Any other property that is not literal data (a spread, a variable, a call, a function under
 * another key) leaves the object as one expression the search cannot take apart, which is counted as not searched, as an
 * object argument is on main. An object written only with literal data yields nothing.
 */
export function routeOptionUnits(options, compiler) {
    const units = [];
    let unread = false;
    for (const property of options.properties) {
        const entered = enteredNodes(property, compiler);
        if (entered === undefined) {
            unread ||= !isLiteralProperty(property, compiler);
            continue;
        }
        units.push(...entered.map((node) => ({ node })));
    }
    if (unread)
        units.push({ node: options });
    return units;
}
/** The nodes a handler or hook key hands the search, or undefined where the property is no such key or holds none the search can enter. */
function enteredNodes(property, compiler) {
    const { ast } = compiler;
    const name = propertyNameText(property, compiler);
    if (name === undefined || !ROUTE_OPTION_HANDLERS.has(name))
        return undefined;
    if (ast.isMethodDeclaration(property))
        return [property];
    if (ast.isShorthandPropertyAssignment(property))
        return [property];
    if (!ast.isPropertyAssignment(property))
        return undefined;
    return enteredValue(property.initializer, compiler);
}
function enteredValue(value, compiler) {
    const { ast } = compiler;
    if (ast.isArrayLiteralExpression(value))
        return isLiteralData(value, compiler) ? undefined : [...value.elements];
    const isFunction = ast.isArrowFunction(value) || ast.isFunctionExpression(value);
    return isFunction || ast.isIdentifier(value) ? [value] : undefined;
}
export function propertyNameText(property, compiler) {
    const { ast } = compiler;
    if (ast.isSpreadAssignment(property))
        return undefined;
    return ast.isIdentifier(property.name) || ast.isStringLiteral(property.name) ? property.name.text : undefined;
}
//# sourceMappingURL=reachability-route-options.js.map