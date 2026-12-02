import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import { frameworkTypesResolved, importedModuleSpecifier, registryFrameworkOf } from "./reachability-framework-types.js";
import { receiverHasMethod } from "./reachability-handler-like.js";
import { GAP_UNTRACED_ROUTE_RECEIVER, UNTRACED_ROUTE_METHODS } from "./reachability-registry.js";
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

/**
 * Whether call has the shape of a route registration on a receiver the types do not trace: a route method or use, a string
 * literal path first, and a function passed after it. An HTTP client's get with a config object, and use with no path, are
 * not that shape.
 */
export function isUntracedRouteShapedCall(call: astns.CallExpression, project: Project, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  if (!ast.isPropertyAccessExpression(call.expression)) return false;
  const callee = call.expression;
  if (!ast.isIdentifier(callee.name) || !UNTRACED_ROUTE_METHODS.has(callee.name.text)) return false;
  if (call.arguments.length < 2 || !ast.isStringLiteral(call.arguments[0])) return false;
  if (!call.arguments.slice(1).some((arg) => isFunctionValued(arg, project, compiler))) return false;
  return !receiverHasMethod(callee, project);
}

/** A function written in place, or a value whose type has a call signature. An untyped value is not counted, because a gap
 * here fails --fail-on-incomplete-coverage. */
function isFunctionValued(arg: astns.Expression, project: Project, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  if (ast.isArrowFunction(arg) || ast.isFunctionExpression(arg)) return true;
  const type = project.checker.getTypeAtLocation(arg);
  if (!type || (type.flags & compiler.typeFlags.Any) !== 0) return false;
  return project.checker.getSignaturesOfType(type, compiler.signatureKind.Call).length > 0;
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
