export function routePathKind(path, project, compiler) {
    return writtenPathKind(path, project, compiler) ?? typedPathKind(project.checker.getTypeAtLocation(path), project, compiler);
}
/** The kind the argument's syntax decides, or undefined when only its type can. */
function writtenPathKind(path, project, compiler) {
    const { ast } = compiler;
    if (ast.isStringLiteral(path) || ast.isNoSubstitutionTemplateLiteral(path))
        return pathTextKind(path.text);
    if (ast.isTemplateExpression(path))
        return path.head.text === "" ? "unread" : pathTextKind(path.head.text);
    if (ast.isRegularExpressionLiteral(path))
        return "route";
    if (ast.isArrayLiteralExpression(path))
        return arrayPathKind(path.elements.map((element) => routePathKind(element, project, compiler)));
    return undefined;
}
function typedPathKind(type, project, compiler) {
    if (!type)
        return "unread";
    if (type.isStringLiteralType())
        return pathTextKind(type.value);
    if (type.getSymbol()?.name === "RegExp")
        return "route";
    const { typeFlags } = compiler;
    if ((type.flags & typeFlags.Object) !== 0)
        return project.checker.isArrayLikeType(type) ? "unread" : "other";
    return (type.flags & notAPath(typeFlags)) !== 0 ? "other" : "unread";
}
/** The types no route path can have. Any other type the scan cannot narrow to a literal (a string, a type parameter, a key
 * or indexed type, a union) may hold one, so it is unread rather than other. */
function notAPath(typeFlags) {
    return (typeFlags.NumberLike |
        typeFlags.BooleanLike |
        typeFlags.BigIntLike |
        typeFlags.ESSymbolLike |
        typeFlags.Undefined |
        typeFlags.Null |
        typeFlags.Void |
        typeFlags.Never);
}
/** An array of paths, as Express takes them: a route when one element is a route path and none is unread. */
function arrayPathKind(kinds) {
    if (kinds.includes("unread"))
        return "unread";
    return kinds.includes("route") ? "route" : "other";
}
function pathTextKind(text) {
    return text.startsWith("/") || text === "*" ? "route" : "other";
}
/** A route path is any string or template literal, whatever its text says: main keys a registration on the literal alone. */
export function isRoutePath(argument, ast) {
    return ast.isStringLiteral(argument) || ast.isNoSubstitutionTemplateLiteral(argument) || ast.isTemplateExpression(argument);
}
//# sourceMappingURL=reachability-route-path.js.map