import { isLiteralPath, pathLabel } from "./reachability-registration-shape.js";
export function useShape(call, callee, ast, sf, judge) {
    if (call.arguments.length === 0 || !judge.isExpress(callee.expression))
        return undefined;
    const first = call.arguments[0];
    return isPathArgument(first, ast, judge) ? { callee, route: pathLabel(first, ast, sf), firstHandler: 1 } : { callee, route: "", firstHandler: 0 };
}
/** A path is a string, a regular expression or a string-typed value, or an array of only those; an array with a function in it is a list of handlers. */
function isPathArgument(node, ast, judge) {
    if (ast.isArrayLiteralExpression(node))
        return node.elements.every((element) => isPathValue(element, ast, judge));
    return isPathValue(node, ast, judge);
}
function isPathValue(node, ast, judge) {
    return isLiteralPath(node, ast) || ast.isRegularExpressionLiteral(node) || judge.isStringTyped(node);
}
export function optionsRouteShape(call, callee, ast, sf) {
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
//# sourceMappingURL=reachability-registration-forms.js.map