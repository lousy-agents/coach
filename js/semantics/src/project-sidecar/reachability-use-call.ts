import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import { readHandlers } from "./reachability-handler-like.js";
import { arrayLikeHoldsCallable, hasHandlerType } from "./reachability-handler-type.js";
import { isRoutePath } from "./reachability-route-path.js";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";

/** A registration the search never enters: it counts among the registrations an all-clear must cover. */
export interface UnenteredRegistration {
  /** Whether a function the registration hands the framework is left unread, so that the search records the gap for it. */
  readonly handlersLeftUnread: boolean;
  /** Whether no handler was found but one argument could not be judged for want of the standard library (see readHandlers). */
  readonly handlersUndecided: boolean;
}

/**
 * A use call is a registration when it has a route path and a handler, as before, or when it hands the framework a function. It
 * leaves a handler unread by the same definition as any registration (see isHandlerLike), with one difference in what a name is:
 * here a name is a handler when it resolves to a function with a body in the code under analysis, not when its type is callable,
 * because Express's router type is callable and a router held in a name is not a function the search could have entered. A call
 * whose callee is not positively package code is unread, so a first-party factory is; a call to a dependency or a Node built-in
 * is middleware it has no business entering.
 */
export function classifyUseCall(call: astns.CallExpression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): UnenteredRegistration | undefined {
  const { ast } = compiler;
  const callee = call.expression;
  if (!ast.isPropertyAccessExpression(callee) || !ast.isIdentifier(callee.name) || callee.name.text !== "use") return undefined;
  const hasPath = call.arguments.length >= 1 && isRoutePath(call.arguments[0], ast);
  const handlers = hasPath ? call.arguments.slice(1) : call.arguments;
  const reading = readHandlers(handlers, project, snapshot, compiler, (value) => isUseHandler(value, project, compiler));
  const registration = { handlersLeftUnread: reading.unread, handlersUndecided: reading.undecided };
  return (hasPath && call.arguments.length >= 2) || reading.unread || reading.undecided ? registration : undefined;
}

/**
 * A name is a handler here when it resolves to a function with a body, or is typed as an array or tuple that holds one; a
 * property access when it resolves to a function or method with a body, or its type is one a framework runs and is not a router.
 * An array or tuple is not a router, which is how a typed array name is told from a router held in a name.
 */
function isUseHandler(value: astns.Expression, project: Project, compiler: AstCompiler): boolean {
  const { ast } = compiler;
  if (ast.isPropertyAccessExpression(value)) return isFunctionHandler(value, project, compiler) || hasHandlerType(value, project, compiler, true);
  return isFunctionHandler(value, project, compiler) || arrayLikeHoldsCallable(value, project, compiler, true);
}

/** A name or property that resolves to a function with a body in the code under analysis. */
function isFunctionHandler(handler: astns.Expression, project: Project, compiler: AstCompiler): boolean {
  const { ast, symbolFlags } = compiler;
  const symbol = ast.isPropertyAccessExpression(handler) ? project.checker.getSymbolAtLocation(handler.name) : ast.isIdentifier(handler) ? project.checker.getSymbolAtLocation(handler) : undefined;
  if (!symbol) return false;
  const resolved = (symbol.flags & symbolFlags.Alias) !== 0 ? project.checker.getAliasedSymbol(symbol) : symbol;
  return (resolved.declarations ?? []).some((declaration) => {
    const node = declaration.resolve(project);
    return node !== undefined && declaresFunctionWithBody(node, ast);
  });
}

function declaresFunctionWithBody(node: astns.Node, ast: AstCompiler["ast"]): boolean {
  if (ast.isFunctionDeclaration(node) || ast.isMethodDeclaration(node)) return node.body !== undefined;
  const initializer = ast.isVariableDeclaration(node) || ast.isPropertyAssignment(node) ? node.initializer : undefined;
  return initializer !== undefined && (ast.isArrowFunction(initializer) || ast.isFunctionExpression(initializer));
}
