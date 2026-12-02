import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import { frameworkTypesResolved, importedModuleSpecifier, registryFrameworkOf } from "./reachability-framework-types.js";
import { receiverHasMethod } from "./reachability-handler-like.js";
import { GAP_UNTRACED_ROUTE_RECEIVER } from "./reachability-registry.js";
import { looksLikeRouteRegistration } from "./reachability-route-shape.js";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";

/** What a file's imports of route framework packages say: whether it has any, as a value or as a type only (`import type
 * { Router } from "express"` is how a file that is handed its router usually says so), and whether all of their types
 * resolved, which decides the remedy the gap can offer. */
export interface RouteImports {
  imports: boolean;
  typesVisible: boolean;
}

export function routeImportsOf(sf: astns.SourceFile, project: Project, compiler: AstCompiler): RouteImports {
  const found: RouteImports = { imports: false, typesVisible: true };
  for (const statement of sf.statements) {
    const specifier = importedModuleSpecifier(statement, compiler.ast);
    const framework = specifier ? registryFrameworkOf(specifier.text) : undefined;
    if (!specifier || framework?.role !== "route") continue;
    found.imports = true;
    found.typesVisible &&= frameworkTypesResolved(specifier, framework, project, compiler);
  }
  return found;
}

/** Whether call has the shape of a route registration (see looksLikeRouteRegistration) on a receiver the types do not
 * trace. */
export function isUntracedRouteShapedCall(call: astns.CallExpression, project: Project, compiler: AstCompiler): boolean {
  return looksLikeRouteRegistration(call, project, compiler) && !receiverHasMethod(call.expression as astns.PropertyAccessExpression, project);
}

export function recordUntracedRouteCall(
  call: astns.CallExpression,
  sf: astns.SourceFile,
  snapshot: ProjectSnapshot,
  acc: ReachabilityAccumulator,
  expressTypesVisible: boolean,
): void {
  const callee = call.expression as astns.PropertyAccessExpression;
  const path = (call.arguments[0] as astns.StringLiteral).text;
  const line = sf.getLineAndCharacterOfPosition(call.getStart(sf)).line + 1;
  const site = `${callee.expression.getText(sf)}.${callee.name.getText(sf)}(${JSON.stringify(path)})`;
  const file = snapshot.toRepoPath(sf.path) ?? sf.fileName;
  acc.recordGap(
    GAP_UNTRACED_ROUTE_RECEIVER,
    `${file}: ${site} at line ${line} registers handlers on a receiver that could not be traced to express, so they were not searched. ` +
      untracedRouteRemedy(expressTypesVisible),
    call,
    sf,
    snapshot,
  );
}

// Only remedies an acceptance row shows to work are offered: committed type declarations let the search trace the receiver
// and find the bypass, and the other two clear the gap by not asking for a complete bypass search.
function untracedRouteRemedy(expressTypesVisible: boolean): string {
  const fallback = "run without --fail-on-incomplete-coverage, or remove required_layer, which turns the bypass search off.";
  return expressTypesVisible
    ? `To clear this, ${fallback}`
    : `To have them searched, commit express's type declarations to the repository; otherwise ${fallback}`;
}
