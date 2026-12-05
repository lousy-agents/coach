import { enterHandler } from "./reachability-handler-entry.js";
import { isRoutePath } from "./reachability-route-path.js";
import { ROUTE_REGISTRATION_METHODS } from "./reachability-registry.js";
export function isRouteRegistrationCall(call, project, compiler) {
    const { ast } = compiler;
    if (!ast.isPropertyAccessExpression(call.expression))
        return false;
    const callee = call.expression;
    if (!ast.isIdentifier(callee.name) || !ROUTE_REGISTRATION_METHODS.has(callee.name.text))
        return false;
    if (call.arguments.length < 2 || !isRoutePath(call.arguments[0], ast))
        return false;
    const receiverType = project.checker.getTypeAtLocation(callee.expression);
    return receiverType !== undefined && project.checker.getPropertyOfType(receiverType, callee.name.text) !== undefined;
}
/**
 * Enters every argument after the path, and each element of an array literal of them: an inline function, or a name that
 * resolves to a function declaration or to a const or unwritten let holding a function, is searched (resolveHandlerFunction).
 * Anything else (an options or config object of any type, a call result, a member access) is one handler the search does not
 * enter, counted as not searched and never read as clean.
 */
export function processRouteRegistration(call, sf, project, snapshot, acc, compiler) {
    for (const argument of call.arguments.slice(1)) {
        const handlers = compiler.ast.isArrayLiteralExpression(argument) ? [...argument.elements] : [argument];
        for (const handler of handlers)
            enterHandler(handler, call, sf, project, snapshot, acc, compiler);
    }
}
//# sourceMappingURL=reachability-routes.js.map