import { containsDynamicImport } from "./reachability-dynamic.js";
import { GAP_DYNAMIC_IMPORT, GAP_UNRESOLVED_HANDLER, ROUTE_REGISTRATION_METHODS } from "./reachability-registry.js";
import { handlerSourceId, resolveHandlerFunction } from "./reachability-handler.js";
import { walkSourceForReachability } from "./reachability-walk.js";
export function isRouteRegistrationCall(call, project, compiler) {
    const { ast } = compiler;
    if (!ast.isPropertyAccessExpression(call.expression))
        return false;
    const callee = call.expression;
    if (!ast.isIdentifier(callee.name) || !ROUTE_REGISTRATION_METHODS.has(callee.name.text))
        return false;
    if (call.arguments.length < 2 || !ast.isStringLiteral(call.arguments[0]))
        return false;
    const receiverType = project.checker.getTypeAtLocation(callee.expression);
    if (!receiverType)
        return false;
    return project.checker.getPropertyOfType(receiverType, callee.name.text) !== undefined;
}
export function processRouteRegistration(call, sf, project, snapshot, acc, compiler) {
    const handlerArg = call.arguments[1];
    const fn = resolveHandlerFunction(handlerArg, project, compiler);
    if (fn) {
        const sourceId = handlerSourceId(fn, call, snapshot, acc, compiler.ast);
        if (sourceId && acc.noteSource(sourceId)) {
            walkSourceForReachability(fn, sourceId, acc, snapshot, project, compiler);
        }
        return;
    }
    if (containsDynamicImport(handlerArg, compiler.ast)) {
        acc.recordGap(GAP_DYNAMIC_IMPORT, "route handler is resolved through a dynamic import, so it cannot be statically added as a reachability source", handlerArg, sf, snapshot);
        return;
    }
    acc.recordGap(GAP_UNRESOLVED_HANDLER, "route handler is neither an inline function nor a locally declared named function (e.g. a handler bound through a member access, a call result, or a variable), so it cannot be statically added as a reachability source", handlerArg, sf, snapshot);
}
//# sourceMappingURL=reachability-routes.js.map