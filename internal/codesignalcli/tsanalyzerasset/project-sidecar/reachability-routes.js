import { enterHandler } from "./reachability-handler-entry.js";
import { isHandlerArgument, receiverHasMethod } from "./reachability-handler-like.js";
import { isRoutePath } from "./reachability-route-path.js";
import { registrationHandlers } from "./reachability-registration-handlers.js";
import { ROUTE_REGISTRATION_METHODS } from "./reachability-registry.js";
/** The method call shaped like a route registration: a registration method, a route path and a handler-like argument. */
function routeShapedCallee(call, project, compiler) {
    const { ast } = compiler;
    if (!ast.isPropertyAccessExpression(call.expression))
        return undefined;
    const callee = call.expression;
    if (!ast.isIdentifier(callee.name) || !ROUTE_REGISTRATION_METHODS.has(callee.name.text))
        return undefined;
    if (call.arguments.length < 2 || !isRoutePath(call.arguments[0], ast))
        return undefined;
    return call.arguments.some((_, index) => index > 0 && isHandlerArgument(call, index, project, compiler)) ? callee : undefined;
}
export function isRouteRegistrationCall(call, project, compiler) {
    const callee = routeShapedCallee(call, project, compiler);
    return callee !== undefined && receiverHasMethod(callee, project);
}
/**
 * A call shaped like a route registration whose receiver the compiler cannot say has the method, such as an optional
 * chain or a union with undefined. The search never enters it, so it counts among the registrations an all-clear must cover
 * and raises no gap of its own.
 */
export function isUnrecognisedRouteRegistrationCall(call, project, compiler) {
    const callee = routeShapedCallee(call, project, compiler);
    return callee !== undefined && !receiverHasMethod(callee, project);
}
export function processRouteRegistration(call, sf, project, snapshot, acc, compiler) {
    acc.recordRegistration();
    const sources = registrationHandlers(call, project, compiler).map((handler) => enterHandler(handler, sf, project, snapshot, acc, compiler));
    const searched = sources.length > 0 && sources.every((source) => source !== undefined && !acc.uncleanSources.has(source));
    if (searched)
        acc.recordSearchedRegistration();
}
//# sourceMappingURL=reachability-routes.js.map