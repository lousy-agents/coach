import { isLiteralPath, pathLabel } from "./reachability-registration-shape.js";
export function useShape(call, callee, ast, sf, judge) {
    if (call.arguments.length === 0 || !judge.isExpress(callee.expression))
        return undefined;
    const first = call.arguments[0];
    const hasPath = isLiteralPath(first, ast) || ast.isRegularExpressionLiteral(first) || ast.isArrayLiteralExpression(first) || judge.isStringTyped(first);
    return hasPath ? { callee, route: pathLabel(first, ast, sf), firstHandler: 1 } : { callee, route: "", firstHandler: 0 };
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