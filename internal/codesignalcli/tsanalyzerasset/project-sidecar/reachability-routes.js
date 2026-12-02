import { containsDynamicImport } from "./reachability-dynamic.js";
import { GAP_DYNAMIC_IMPORT, GAP_UNRESOLVED_HANDLER } from "./reachability-registry.js";
import { isExpressRouter, isExpressTyped } from "./reachability-express.js";
import { handlerCandidates } from "./reachability-handler-arguments.js";
import { isCallToPackage } from "./reachability-package-call.js";
import { registrationShape } from "./reachability-registration.js";
import { handlerSourceId, resolveHandlerFunction } from "./reachability-handler.js";
import { walkSourceForReachability } from "./reachability-walk.js";
export function isRouteRegistrationCall(call, project, compiler, sf) {
    const shape = registrationShape(call, compiler.ast, sf, receiverJudge(project, compiler));
    if (shape === undefined)
        return false;
    const receiverType = project.checker.getTypeAtLocation(shape.callee.expression);
    if (!receiverType)
        return false;
    return project.checker.getPropertyOfType(receiverType, shape.callee.name.text) !== undefined;
}
function receiverJudge(project, compiler) {
    return {
        isExpress: (expression) => isExpressTyped(expression, project),
        isStringTyped: (expression) => {
            const type = project.checker.getTypeAtLocation(expression);
            return type !== undefined && (type.isStringLiteralType() || project.checker.typeToString(type) === "string");
        },
    };
}
export function processRouteRegistration(call, sf, project, snapshot, acc, compiler) {
    const shape = registrationShape(call, compiler.ast, sf, receiverJudge(project, compiler));
    if (shape === undefined)
        return;
    for (const candidate of handlerCandidates(call, shape, compiler.ast)) {
        processHandlerCandidate(candidate, shape, sf, project, snapshot, acc, compiler);
    }
}
function processHandlerCandidate(candidate, shape, sf, project, snapshot, acc, compiler) {
    const { node } = candidate;
    const fn = resolveHandlerFunction(node, project, compiler);
    if (fn) {
        const sourceId = handlerSourceId(fn, shape, snapshot, acc, compiler.ast);
        if (sourceId && acc.noteSource(sourceId)) {
            walkSourceForReachability(fn, sourceId, acc, snapshot, project, compiler);
        }
        return;
    }
    if (!candidate.expected || isNotAHandler(node, project, snapshot, compiler))
        return;
    if (containsDynamicImport(node, compiler.ast)) {
        acc.recordGap(GAP_DYNAMIC_IMPORT, "route handler is resolved through a dynamic import, so it cannot be statically added as a reachability source", node, sf, snapshot);
        return;
    }
    acc.recordGap(GAP_UNRESOLVED_HANDLER, "route handler is neither an inline function nor a locally declared named function (e.g. a handler bound through a member access, a call to a function of this project, a spread, or a variable), so it cannot be statically added as a reachability source", node, sf, snapshot);
}
/**
 * A router mounted on a path registers its own routes where they are written, and middleware that a package supplies
 * is not code of this project, so neither is a handler to enter or a gap to report.
 */
function isNotAHandler(node, project, snapshot, compiler) {
    if (compiler.ast.isCallExpression(node))
        return isCallToPackage(node, project, snapshot, compiler);
    return isExpressRouter(node, project);
}
//# sourceMappingURL=reachability-routes.js.map