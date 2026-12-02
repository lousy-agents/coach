export function routePathKind(path, project, compiler) {
    const { ast } = compiler;
    if (ast.isStringLiteral(path) || ast.isNoSubstitutionTemplateLiteral(path))
        return pathTextKind(path.text);
    if (ast.isTemplateExpression(path))
        return path.head.text === "" ? "unread" : pathTextKind(path.head.text);
    if (ast.isRegularExpressionLiteral(path))
        return "route";
    if (ast.isArrayLiteralExpression(path))
        return arrayPathKind(path.elements.map((element) => routePathKind(element, project, compiler)));
    const type = project.checker.getTypeAtLocation(path);
    if (!type)
        return "unread";
    if (type.isStringLiteralType())
        return pathTextKind(type.value);
    if (type.getSymbol()?.name === "RegExp")
        return "route";
    const { typeFlags } = compiler;
    if ((type.flags & typeFlags.Object) !== 0 && project.checker.isArrayLikeType(type))
        return "unread";
    const unreadable = typeFlags.Any | typeFlags.Unknown | typeFlags.String | typeFlags.TemplateLiteral | typeFlags.StringMapping | typeFlags.Union | typeFlags.Intersection;
    return (type.flags & unreadable) !== 0 ? "unread" : "other";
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
//# sourceMappingURL=reachability-route-path.js.map