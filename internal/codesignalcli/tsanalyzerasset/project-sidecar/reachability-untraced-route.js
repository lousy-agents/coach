import { importedModuleSpecifier, registryFrameworkOf } from "./reachability-framework-types.js";
import { receiverHasMethod } from "./reachability-handler-like.js";
import { GAP_UNTRACED_ROUTE_RECEIVER, UNTRACED_ROUTE_METHODS } from "./reachability-registry.js";
/** Whether sf imports a route framework package, as a value or as a type only: `import type { Router } from "express"` is how
 * a file that is handed its router usually says so. */
export function importsRoutePackage(sf, ast) {
    return sf.statements.some((statement) => {
        const specifier = importedModuleSpecifier(statement, ast);
        return specifier !== undefined && registryFrameworkOf(specifier.text)?.role === "route";
    });
}
/**
 * Whether call has the shape of a route registration on a receiver the types do not trace: a route method or use, a string
 * literal path first, and a function passed after it. An HTTP client's get with a config object, and use with no path, are
 * not that shape.
 */
export function isUntracedRouteShapedCall(call, project, compiler) {
    const { ast } = compiler;
    if (!ast.isPropertyAccessExpression(call.expression))
        return false;
    const callee = call.expression;
    if (!ast.isIdentifier(callee.name) || !UNTRACED_ROUTE_METHODS.has(callee.name.text))
        return false;
    if (call.arguments.length < 2 || !ast.isStringLiteral(call.arguments[0]))
        return false;
    if (!call.arguments.slice(1).some((arg) => isFunctionValued(arg, project, compiler)))
        return false;
    return !receiverHasMethod(callee, project);
}
/** A function written in place, or a value whose type has a call signature. An untyped value is not counted, because a gap
 * here fails --fail-on-incomplete-coverage. */
function isFunctionValued(arg, project, compiler) {
    const { ast } = compiler;
    if (ast.isArrowFunction(arg) || ast.isFunctionExpression(arg))
        return true;
    const type = project.checker.getTypeAtLocation(arg);
    if (!type || (type.flags & compiler.typeFlags.Any) !== 0)
        return false;
    return project.checker.getSignaturesOfType(type, compiler.signatureKind.Call).length > 0;
}
export function recordUntracedRouteCall(call, sf, snapshot, acc) {
    const callee = call.expression;
    const path = call.arguments[0].text;
    const line = sf.getLineAndCharacterOfPosition(call.getStart(sf)).line + 1;
    const site = `${callee.expression.getText(sf)}.${callee.name.getText(sf)}(${JSON.stringify(path)})`;
    acc.recordGap(GAP_UNTRACED_ROUTE_RECEIVER, `${site} at line ${line} registers handlers on a receiver that could not be traced to express, so they were not searched. ` +
        "To have them searched, declare or import the router where it is registered, so the import can be followed; " +
        "or narrow required_layer to leave this file out; or run without --fail-on-incomplete-coverage.", call, sf, snapshot);
}
//# sourceMappingURL=reachability-untraced-route.js.map