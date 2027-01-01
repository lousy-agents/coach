import type * as astns from "typescript/unstable/ast";

import { expressReceiverOf } from "./reachability-express-origin.js";
import type { OriginContext } from "./reachability-origin.js";
import { isCallToPackage } from "./reachability-package-call.js";
import { looksLikeRouteRegistration } from "./reachability-route-shape.js";
import { receiverHasMethod } from "./reachability-routes.js";

/**
 * Whether recognising a file's Express applications by where they come from leaves none of its routes unsearched. It does not
 * when a call with a route registration's shape is on a receiver that is not traced to express, or when an application the file
 * creates is handed to code that may register routes on it: a first-party function, or anything the scan cannot read. Using the
 * application as a receiver, mounting it or a router on it, exporting it and handing it to a package (`http.createServer(app)`)
 * are not that.
 */
export function expressRoutesAreSearchable(sf: astns.SourceFile, context: OriginContext): boolean {
  return !hasUntracedRouteCall(sf, context) && !handsApplicationToFirstPartyCode(sf, context);
}

function hasUntracedRouteCall(sf: astns.SourceFile, context: OriginContext): boolean {
  const { project, compiler } = context;
  return anyNode(sf, (node) => {
    if (!compiler.ast.isCallExpression(node) || !looksLikeRouteRegistration(node, project, compiler)) return false;
    const callee = node.expression as astns.PropertyAccessExpression;
    return !receiverHasMethod(callee, project) && expressReceiverOf(callee.expression, context) === "not_express";
  });
}

function handsApplicationToFirstPartyCode(sf: astns.SourceFile, context: OriginContext): boolean {
  const created = applicationSymbols(sf, context);
  return created.size > 0 && anyNode(sf, (node) => context.compiler.ast.isIdentifier(node) && isEscapingUse(node, created, context));
}

/** The symbols of the variables in the file that hold an Express application or router. */
function applicationSymbols(sf: astns.SourceFile, context: OriginContext): ReadonlySet<number | string> {
  const { ast } = context.compiler;
  const symbols = new Set<number | string>();
  const visit = (node: astns.Node): void => {
    if (ast.isVariableDeclaration(node) && ast.isIdentifier(node.name) && node.initializer !== undefined && expressReceiverOf(node.initializer, context) === "express") {
      const symbol = context.project.checker.getSymbolAtLocation(node.name);
      if (symbol !== undefined) symbols.add(symbol.id);
    }
    node.forEachChild(visit);
  };
  visit(sf);
  return symbols;
}

function isEscapingUse(identifier: astns.Identifier, created: ReadonlySet<number | string>, context: OriginContext): boolean {
  const { ast } = context.compiler;
  const symbol = context.project.checker.getSymbolAtLocation(identifier);
  if (symbol === undefined || !created.has(symbol.id)) return false;
  const parent = identifier.parent;
  if (ast.isPropertyAccessExpression(parent) || ast.isExportAssignment(parent) || ast.isExportSpecifier(parent) || ast.isVariableDeclaration(parent)) return false;
  return !(ast.isCallExpression(parent) && isMountOrPackageCall(parent, context));
}

function isMountOrPackageCall(call: astns.CallExpression, context: OriginContext): boolean {
  const { ast } = context.compiler;
  const isUse = ast.isPropertyAccessExpression(call.expression) && call.expression.name.text === "use";
  return isUse || isCallToPackage(call, context.project, context.snapshot, context.compiler);
}

/** Whether predicate holds for the node or any node below it. */
function anyNode(root: astns.Node, predicate: (node: astns.Node) => boolean): boolean {
  let found = false;
  const visit = (node: astns.Node): void => {
    if (found) return;
    if (predicate(node)) {
      found = true;
      return;
    }
    node.forEachChild(visit);
  };
  visit(root);
  return found;
}
