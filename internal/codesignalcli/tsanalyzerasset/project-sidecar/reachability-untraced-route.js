import { frameworkTypesResolved, registryFrameworkOf } from "./reachability-framework-types.js";
import { importedModuleSpecifier } from "./reachability-import-specifiers.js";
import { GAP_SPECIFIER_HOP_CAP, GAP_UNREAD_ROUTE_PATH, GAP_UNTRACED_ROUTE_RECEIVER, REACHABILITY_FRAMEWORK_PACKAGES, ROUTE_REGISTRATION_METHODS, } from "./reachability-registry.js";
import { ORIGIN_HOP_CAP } from "./reachability-origin.js";
import { routePathKind } from "./reachability-route-path.js";
import { receiverHasMethod } from "./reachability-routes.js";
import { looksLikeRouteRegistration } from "./reachability-route-shape.js";
import { VIRTUAL_ROOT } from "./vfs.js";
export function routeImportsOf(sf, project, compiler) {
    const found = { imports: false, typesVisible: true, packages: [] };
    for (const statement of sf.statements) {
        const specifier = importedModuleSpecifier(statement, compiler.ast);
        const framework = specifier ? registryFrameworkOf(specifier.text) : undefined;
        if (!specifier || framework?.role !== "route")
            continue;
        found.imports = true;
        if (!found.packages.includes(framework.packageName))
            found.packages.push(framework.packageName);
        found.typesVisible &&= frameworkTypesResolved(specifier, framework, project, compiler);
    }
    return found;
}
/** The gap a route-shaped call (see looksLikeRouteRegistration) that the search will not enter raises: one on a receiver the
 * types do not trace, in a file that sees express's types, or a typed route registration whose path the scan cannot read,
 * in such a file or on a receiver whose type express's declarations give, wherever it was imported from. A typed call with
 * a route path is a route the search enters, and so raises none. */
export function unsearchedRouteCallGap(call, project, compiler, routeImports) {
    if (!looksLikeRouteRegistration(call, project, compiler))
        return undefined;
    const callee = call.expression;
    const fileSeesExpress = routeImports.imports && routeImports.typesVisible;
    if (!receiverHasMethod(callee, project))
        return fileSeesExpress ? GAP_UNTRACED_ROUTE_RECEIVER : undefined;
    if (!ROUTE_REGISTRATION_METHODS.has(callee.name.text) || routePathKind(call.arguments[0], project, compiler) !== "unread")
        return undefined;
    return fileSeesExpress || receiverTypeFromRoutePackage(callee, project) ? GAP_UNREAD_ROUTE_PATH : undefined;
}
function unsearchedRouteReason(code, routeImports) {
    if (code === GAP_UNTRACED_ROUTE_RECEIVER) {
        return `registers handlers on a receiver that could not be traced to ${routeImports.packages.join(" or ")}, so they were not searched. To clear this,`;
    }
    if (code === GAP_SPECIFIER_HOP_CAP) {
        return `registers handlers on a receiver whose import comes through more than ${ORIGIN_HOP_CAP} first-party re-exports, which the search does not follow to where it is created, so they were not searched. To clear this, import it from the module that creates it, or`;
    }
    return "registers handlers at a path the scan could not read, so they were not searched. To clear this, write the path as a string literal or a const, or";
}
export function recordUnsearchedRouteCall(call, code, sf, snapshot, acc, ast, routeImports) {
    const callee = call.expression;
    const path = call.arguments[0];
    const shownPath = ast.isStringLiteral(path) ? JSON.stringify(path.text) : path.getText(sf);
    const line = sf.getLineAndCharacterOfPosition(call.getStart(sf)).line + 1;
    const site = `${callee.expression.getText(sf)}.${callee.name.getText(sf)}(${shownPath})`;
    const file = snapshot.toRepoPath(sf.path) ?? sf.fileName;
    acc.recordGap(code, `${file}: ${site} at line ${line} ${unsearchedRouteReason(code, routeImports)} run without --fail-on-incomplete-coverage, or remove required_layer, which turns the bypass search off.`, call, sf, snapshot);
}
/** Whether the method the call names is declared by a route package's own declarations (express, or its @types packages),
 * as on a router imported from another file, or on a type of the user's that extends or intersects express's Router, so
 * its registrations are routes though the registering file imports no express. */
function receiverTypeFromRoutePackage(callee, project) {
    const receiver = project.checker.getTypeAtLocation(callee.expression);
    const method = receiver ? project.checker.getPropertyOfType(receiver, callee.name.text) : undefined;
    const declaration = method?.declarations?.[0]?.resolve(project);
    if (!declaration)
        return false;
    const path = declaration.getSourceFile().path;
    return ROUTE_PACKAGE_DIRECTORIES.some((directory) => path.startsWith(`${VIRTUAL_ROOT}/node_modules/${directory}/`));
}
const ROUTE_PACKAGE_DIRECTORIES = REACHABILITY_FRAMEWORK_PACKAGES.filter((framework) => framework.role === "route").flatMap((framework) => [framework.packageName, `@types/${framework.packageName}`, `@types/${framework.packageName}-serve-static-core`]);
//# sourceMappingURL=reachability-untraced-route.js.map