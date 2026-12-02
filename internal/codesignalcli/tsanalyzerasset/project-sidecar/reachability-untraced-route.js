import { frameworkTypesResolved, importedModuleSpecifier, registryFrameworkOf } from "./reachability-framework-types.js";
import { receiverHasMethod } from "./reachability-handler-like.js";
import { GAP_UNTRACED_ROUTE_RECEIVER } from "./reachability-registry.js";
import { looksLikeRouteRegistration } from "./reachability-route-shape.js";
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
/** Whether call has the shape of a route registration (see looksLikeRouteRegistration) on a receiver the types do not
 * trace. */
export function isUntracedRouteShapedCall(call, project, compiler) {
    return looksLikeRouteRegistration(call, project, compiler) && !receiverHasMethod(call.expression, project);
}
export function recordUntracedRouteCall(call, sf, snapshot, acc, expressTypesVisible) {
    const callee = call.expression;
    const path = call.arguments[0].text;
    const line = sf.getLineAndCharacterOfPosition(call.getStart(sf)).line + 1;
    const site = `${callee.expression.getText(sf)}.${callee.name.getText(sf)}(${JSON.stringify(path)})`;
    const file = snapshot.toRepoPath(sf.path) ?? sf.fileName;
    acc.recordGap(GAP_UNTRACED_ROUTE_RECEIVER, `${file}: ${site} at line ${line} registers handlers on a receiver that could not be traced to express, so they were not searched. ` +
        untracedRouteRemedy(expressTypesVisible), call, sf, snapshot);
}
// Only remedies an acceptance row shows to work are offered: committed type declarations let the search trace the receiver
// and find the bypass, and the other two clear the gap by not asking for a complete bypass search.
function untracedRouteRemedy(expressTypesVisible) {
    const fallback = "run without --fail-on-incomplete-coverage, or remove required_layer, which turns the bypass search off.";
    return expressTypesVisible
        ? `To clear this, ${fallback}`
        : `To have them searched, commit express's type declarations to the repository; otherwise ${fallback}`;
}
//# sourceMappingURL=reachability-untraced-route.js.map