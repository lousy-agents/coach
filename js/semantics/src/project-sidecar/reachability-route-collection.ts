import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { siteOf, type ReachabilityAccumulator } from "./reachability-accumulator.js";
import { GAP_SPECIFIER_HOP_CAP, GAP_UNRESOLVED_HANDLER } from "./reachability-registry.js";
import { isRouteRegistrationCall, processRouteRegistration } from "./reachability-routes.js";
import { isHopCappedRouteCall } from "./reachability-specifier-hop-cap.js";
import { classifyUnenteredRegistration } from "./reachability-unentered-registrations.js";
import type { AstCompiler } from "./reachability-types.js";
import { recordUnsearchedRouteCall, routeImportsOf, unsearchedRouteCallGap, type RouteImports } from "./reachability-untraced-route.js";
import type { ProjectSnapshot } from "./vfs.js";

function recordUnenteredRegistration(
  call: astns.CallExpression,
  sf: astns.SourceFile,
  project: Project,
  snapshot: ProjectSnapshot,
  acc: ReachabilityAccumulator,
  compiler: AstCompiler,
  routeImports: RouteImports,
): void {
  if (isHopCappedRouteCall(call, project, snapshot, compiler)) {
    recordUnsearchedRouteCall(call, GAP_SPECIFIER_HOP_CAP, sf, snapshot, acc, compiler.ast, routeImports);
    acc.recordRegistration();
    return;
  }
  const untracedGap = unsearchedRouteCallGap(call, project, compiler, routeImports);
  if (untracedGap !== undefined) {
    recordUnsearchedRouteCall(call, untracedGap, sf, snapshot, acc, compiler.ast, routeImports);
    acc.recordRegistration();
    return;
  }
  const unentered = classifyUnenteredRegistration(call, project, snapshot, compiler);
  if (unentered === undefined) return;
  acc.recordRegistration();
  if (!unentered.handlersLeftUnread) {
    if (unentered.handlersUndecided) acc.recordUndecidedRegistration();
    return;
  }
  // A file that imports express with its types unresolved is already named by the framework-types cause, which says its routes
  // were not searched, so the registration is counted and not reported a second time.
  if (routeImports.imports && !routeImports.typesVisible) return;
  acc.recordGap(
    GAP_UNRESOLVED_HANDLER,
    `route registration whose handlers the search does not enter (a registration through an expression, a receiver or a form the search does not follow), so they are not searched (at ${siteOf(call, sf, snapshot)})`,
    call,
    sf,
    snapshot,
  );
}

export function collectRouteRegistrations(
  sf: astns.SourceFile,
  project: Project,
  snapshot: ProjectSnapshot,
  acc: ReachabilityAccumulator,
  compiler: AstCompiler,
): void {
  const { ast } = compiler;
  // Where the file cannot see express's types, the framework-types cause already says its routes were not searched, so the
  // untraced-receiver gap would only say it again.
  const routeImports = routeImportsOf(sf, project, compiler);
  const visit = (node: astns.Node): void => {
    if (ast.isCallExpression(node) && isRouteRegistrationCall(node, project, snapshot, compiler)) {
      processRouteRegistration(node, sf, project, snapshot, acc, compiler);
    } else if (ast.isCallExpression(node)) {
      recordUnenteredRegistration(node, sf, project, snapshot, acc, compiler, routeImports);
    }
    node.forEachChild(visit);
  };
  visit(sf);
}
