import { frameworkTypesResolved, registryFrameworkOf } from "./reachability-framework-types.js";
import { importedModuleSpecifier } from "./reachability-import-specifiers.js";
import { receiverHasMethod } from "./reachability-handler-like.js";
import { GAP_UNREAD_ROUTE_PATH, GAP_UNTRACED_ROUTE_RECEIVER, ROUTE_REGISTRATION_METHODS } from "./reachability-registry.js";
import { looksLikeRouteRegistration, routePathKind } from "./reachability-route-shape.js";
export function routeImportsOf(sf, project, compiler) {
    const found = { imports: false, typesVisible: true };
    for (const statement of sf.statements) {
        const specifier = importedModuleSpecifier(statement, compiler.ast);
        const framework = specifier ? registryFrameworkOf(specifier.text) : undefined;
        if (!specifier || framework?.role !== "route")
            continue;
        found.imports = true;
        found.typesVisible &&= frameworkTypesResolved(specifier, framework, project, compiler);
    }
    return found;
}
/** The gap a route-shaped call (see looksLikeRouteRegistration) that the search will not enter raises: one on a receiver the
 * types do not trace, or a typed route registration whose path the scan cannot read. A typed call with a route path is a
 * route the search enters, and so raises none. */
export function unsearchedRouteCallGap(call, project, compiler) {
    if (!looksLikeRouteRegistration(call, project, compiler))
        return undefined;
    const callee = call.expression;
    if (!receiverHasMethod(callee, project))
        return GAP_UNTRACED_ROUTE_RECEIVER;
    if (ROUTE_REGISTRATION_METHODS.has(callee.name.text) && routePathKind(call.arguments[0], project, compiler) === "unread") {
        return GAP_UNREAD_ROUTE_PATH;
    }
    return undefined;
}
const UNSEARCHED_ROUTE_REASONS = {
    [GAP_UNTRACED_ROUTE_RECEIVER]: "registers handlers on a receiver that could not be traced to express, so they were not searched. To clear this,",
    [GAP_UNREAD_ROUTE_PATH]: "registers handlers at a path the scan could not read, so they were not searched. To clear this, write the path as a string literal or a const, or",
};
export function recordUnsearchedRouteCall(call, code, sf, snapshot, acc, ast) {
    const callee = call.expression;
    const path = call.arguments[0];
    const shownPath = ast.isStringLiteral(path) ? JSON.stringify(path.text) : path.getText(sf);
    const line = sf.getLineAndCharacterOfPosition(call.getStart(sf)).line + 1;
    const site = `${callee.expression.getText(sf)}.${callee.name.getText(sf)}(${shownPath})`;
    const file = snapshot.toRepoPath(sf.path) ?? sf.fileName;
    acc.recordGap(code, `${file}: ${site} at line ${line} ${UNSEARCHED_ROUTE_REASONS[code]} run without --fail-on-incomplete-coverage, or remove required_layer, which turns the bypass search off.`, call, sf, snapshot);
}
//# sourceMappingURL=reachability-untraced-route.js.map