import { expressReceiverOf } from "./reachability-express-origin.js";
import { enterHandler } from "./reachability-handler-entry.js";
import { isRoutePath, routePathKind } from "./reachability-route-path.js";
import { ROUTE_REGISTRATION_METHODS } from "./reachability-registry.js";
/** The method call shaped like a route registration: a registration method and a route path, then at least one more argument. */
export function routeShapedCallee(call, ast) {
    if (!ast.isPropertyAccessExpression(call.expression))
        return undefined;
    const callee = call.expression;
    if (!ast.isIdentifier(callee.name) || !ROUTE_REGISTRATION_METHODS.has(callee.name.text))
        return undefined;
    return call.arguments.length >= 2 && isRoutePath(call.arguments[0], ast) ? callee : undefined;
}
export function receiverHasMethod(callee, project) {
    const receiverType = project.checker.getTypeAtLocation(callee.expression);
    return receiverType !== undefined && project.checker.getPropertyOfType(receiverType, callee.name.text) !== undefined;
}
/**
 * Whether the call is a registration the search enters: a registration method on a receiver that has it, or that comes from an
 * import of express whose types the snapshot does not hold (see expressReceiverOf), with a string or template
 * literal path, or, where the path is not written as a literal, a path the types show to be a route path (a const, a regular
 * expression, an array of them). A template that starts with a substitution is the exception: the scan cannot read where it points, so it
 * is left to the unread-path gap (see reachability-untraced-route.ts) instead of being entered as a route.
 */
export function isRouteRegistrationCall(call, project, snapshot, compiler) {
    const callee = routeShapedCallee(call, compiler.ast) ?? typedRoutePathCallee(call, project, compiler);
    if (callee === undefined || !receivesRegistrations(callee, project, snapshot, compiler))
        return false;
    const path = call.arguments[0];
    return !(compiler.ast.isTemplateExpression(path) && path.head.text === "");
}
/** Whether the receiver's type has the method, which is what decides wherever the types resolve, or else it comes from express. */
export function receivesRegistrations(callee, project, snapshot, compiler) {
    return receiverHasMethod(callee, project) || expressReceiverOf(callee.expression, { project, snapshot, compiler }) === "express";
}
function typedRoutePathCallee(call, project, compiler) {
    const { ast } = compiler;
    if (!ast.isPropertyAccessExpression(call.expression) || !ast.isIdentifier(call.expression.name))
        return undefined;
    if (!ROUTE_REGISTRATION_METHODS.has(call.expression.name.text) || call.arguments.length < 2)
        return undefined;
    return routePathKind(call.arguments[0], project, compiler) === "route" ? call.expression : undefined;
}
/**
 * Enters every argument after the path, and each element of an array literal of them: an inline function, or a name that
 * resolves to a function declaration or to a const or unwritten let holding a function, is searched (resolveHandlerFunction).
 * Anything else (an options or config object of any type, a call result, a member access) is one handler the search does not
 * enter, counted as not searched and never read as clean. The registration counts as searched when it
 * entered every one of them and none of the walks met a gap.
 */
export function processRouteRegistration(call, sf, project, snapshot, acc, compiler) {
    acc.recordRegistration();
    const handlers = call.arguments.slice(1).flatMap((argument) => (compiler.ast.isArrayLiteralExpression(argument) ? [...argument.elements] : [argument]));
    const bySpecifier = !receiverHasMethod(call.expression, project);
    const sources = handlers.map((handler) => enterHandler(handler, call, sf, project, snapshot, acc, compiler, bySpecifier));
    const searched = sources.length > 0 && sources.every((source) => source !== undefined && !acc.uncleanSources.has(source));
    if (searched)
        acc.recordSearchedRegistration();
}
//# sourceMappingURL=reachability-routes.js.map