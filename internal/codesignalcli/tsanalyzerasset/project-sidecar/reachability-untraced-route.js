import { frameworkTypesResolved, registryFrameworkOf } from "./reachability-framework-types.js";
import { importedModuleSpecifier } from "./reachability-import-specifiers.js";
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
export function recordUntracedRouteCall(call, sf, snapshot, acc) {
    const callee = call.expression;
    const path = call.arguments[0].text;
    const line = sf.getLineAndCharacterOfPosition(call.getStart(sf)).line + 1;
    const site = `${callee.expression.getText(sf)}.${callee.name.getText(sf)}(${JSON.stringify(path)})`;
    const file = snapshot.toRepoPath(sf.path) ?? sf.fileName;
    acc.recordGap(GAP_UNTRACED_ROUTE_RECEIVER, `${file}: ${site} at line ${line} registers handlers on a receiver that could not be traced to express, so they were not searched. ` +
        "To clear this, run without --fail-on-incomplete-coverage, or remove required_layer, which turns the bypass search off.", call, sf, snapshot);
}
//# sourceMappingURL=reachability-untraced-route.js.map