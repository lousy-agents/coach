import { UNTRACED_ROUTE_METHODS } from "./reachability-registry.js";
export function routePathKind(path, project, compiler) {
    const { ast } = compiler;
    if (ast.isStringLiteral(path) || ast.isNoSubstitutionTemplateLiteral(path))
        return pathTextKind(path.text);
    if (ast.isTemplateExpression(path))
        return path.head.text === "" ? "unread" : pathTextKind(path.head.text);
    const type = project.checker.getTypeAtLocation(path);
    if (!type)
        return "unread";
    if (type.isStringLiteralType())
        return pathTextKind(type.value);
    const { typeFlags } = compiler;
    const unreadable = typeFlags.Any | typeFlags.Unknown | typeFlags.String | typeFlags.TemplateLiteral | typeFlags.StringMapping | typeFlags.Union | typeFlags.Intersection;
    return (type.flags & unreadable) !== 0 ? "unread" : "other";
}
function pathTextKind(text) {
    return text.startsWith("/") || text === "*" ? "route" : "other";
}
/**
 * Whether call reads as an Express route registration from its syntax and its argument types alone: a route method or use, a
 * first argument that is a route path or a string the scan cannot read (see routePathKind), and a function passed after it.
 * An HTTP client's get with a config object, a cache or Redis get with a key and a callback, and use with no path are not
 * that shape. This is the one definition of the shape; a check that also asks the types about the receiver builds on it.
 */
export function looksLikeRouteRegistration(call, project, compiler) {
    const { ast } = compiler;
    if (!ast.isPropertyAccessExpression(call.expression))
        return false;
    const callee = call.expression;
    if (!ast.isIdentifier(callee.name) || !UNTRACED_ROUTE_METHODS.has(callee.name.text))
        return false;
    const [path, ...rest] = call.arguments;
    if (!path || routePathKind(path, project, compiler) === "other")
        return false;
    return rest.some((arg) => isFunctionValued(arg, project, compiler));
}
/** A function written in place, or a value whose type has a call signature. An untyped value is not counted, because a gap
 * raised on this shape fails --fail-on-incomplete-coverage. */
function isFunctionValued(arg, project, compiler) {
    const { ast } = compiler;
    if (ast.isArrowFunction(arg) || ast.isFunctionExpression(arg))
        return true;
    const type = project.checker.getTypeAtLocation(arg);
    if (!type || (type.flags & compiler.typeFlags.Any) !== 0)
        return false;
    return project.checker.getSignaturesOfType(type, compiler.signatureKind.Call).length > 0;
}
//# sourceMappingURL=reachability-route-shape.js.map