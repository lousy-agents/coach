import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { isCallToPackage } from "./reachability-package-call.js";
import { isRoutePath } from "./reachability-route-path.js";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";

/** A registration the search never enters: it counts among the registrations an all-clear must cover. */
export interface UnenteredRegistration {
  /** Whether a function the registration hands the framework is left unread, so that the search records the gap for it. */
  readonly handlersLeftUnread: boolean;
}

/**
 * A use call is a registration when it has a route path and a handler, as before, or when it hands the framework a function. It
 * leaves a handler unread when it is given a function, or a call whose callee is not positively package code: unknown is not
 * package, so a first-party factory is unread code. A router held in a name and an object are not functions the search could
 * have entered, and a call to a dependency or a Node built-in is middleware it has no business entering.
 */
export function classifyUseCall(call: astns.CallExpression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): UnenteredRegistration | undefined {
  const { ast } = compiler;
  const callee = call.expression;
  if (!ast.isPropertyAccessExpression(callee) || !ast.isIdentifier(callee.name) || callee.name.text !== "use") return undefined;
  const hasPath = call.arguments.length >= 1 && isRoutePath(call.arguments[0], ast);
  const handlers = hasPath ? call.arguments.slice(1) : call.arguments;
  const leavesUnread = handlers.some((handler) => isFunctionHandler(handler, project, compiler) || isCallNotToPackage(handler, project, snapshot, compiler));
  if (hasPath && call.arguments.length >= 2) return { handlersLeftUnread: leavesUnread };
  return leavesUnread ? { handlersLeftUnread: true } : undefined;
}

function isCallNotToPackage(handler: astns.Expression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): boolean {
  return compiler.ast.isCallExpression(handler) && !isCallToPackage(handler, project, snapshot, compiler);
}

/** An inline function, or a name that resolves to a function with a body in the code under analysis. */
function isFunctionHandler(handler: astns.Expression, project: Project, compiler: AstCompiler): boolean {
  const { ast, symbolFlags } = compiler;
  if (ast.isArrowFunction(handler) || ast.isFunctionExpression(handler)) return true;
  if (!ast.isIdentifier(handler)) return false;
  const symbol = project.checker.getSymbolAtLocation(handler);
  if (!symbol) return false;
  const resolved = (symbol.flags & symbolFlags.Alias) !== 0 ? project.checker.getAliasedSymbol(symbol) : symbol;
  return (resolved.declarations ?? []).some((declaration) => {
    const node = declaration.resolve(project);
    if (node === undefined) return false;
    if (ast.isFunctionDeclaration(node)) return node.body !== undefined;
    return ast.isVariableDeclaration(node) && node.initializer !== undefined && (ast.isArrowFunction(node.initializer) || ast.isFunctionExpression(node.initializer));
  });
}
