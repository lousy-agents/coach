import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import type { AstCompiler } from "./reachability-types.js";
import { boundHandler, type ResolvedHandler } from "./reachability-handler-binding.js";
import type { ProjectSnapshot } from "./vfs.js";

/**
 * Resolves a handler node to the function whose body is searched: an inline
 * arrow or function expression is the handler itself; an identifier, or a
 * shorthand route-options property, resolves through the checker -- following
 * aliases, so an import or a re-export of a first-party handler resolves too --
 * to a named function declaration or a variable that holds a function
 * (boundHandler).
 */
export function resolveHandlerFunction(handler: astns.Node, project: Project, compiler: AstCompiler): ResolvedHandler | undefined {
  const { ast, symbolFlags } = compiler;
  if (ast.isArrowFunction(handler) || ast.isFunctionExpression(handler)) return { fn: handler };
  const symbol = handlerSymbol(handler, project, compiler);
  if (!symbol) return undefined;
  const resolvedSymbol = (symbol.flags & symbolFlags.Alias) !== 0 ? project.checker.getAliasedSymbol(symbol) : symbol;
  const declNode = resolvedSymbol.declarations?.[0]?.resolve(project);
  if (!declNode) return undefined;
  if (ast.isFunctionDeclaration(declNode) && declNode.name) return { fn: declNode, name: declNode.name.text };
  return boundHandler(declNode, resolvedSymbol, project, compiler);
}

function handlerSymbol(handler: astns.Node, project: Project, compiler: AstCompiler) {
  const { ast } = compiler;
  if (ast.isShorthandPropertyAssignment(handler)) return project.checker.getShorthandAssignmentValueSymbol(handler);
  return ast.isIdentifier(handler) ? project.checker.getSymbolAtLocation(handler) : undefined;
}

/**
 * A handler with a name -- a function declaration, or the variable that holds
 * one -- is identified by it. An inline handler has none, so it is identified
 * by the registration it sits in -- method and route, plus its position among
 * inline handlers registered under the same label in the file, which keeps
 * them apart without tying the id to a line number. Both keep the
 * "file:<repo path>#<name>" shape the Go side parses.
 */
export function handlerSourceId(
  handler: ResolvedHandler,
  registration: astns.CallExpression,
  snapshot: ProjectSnapshot,
  acc: ReachabilityAccumulator,
  ast: typeof astns,
): string | undefined {
  const repoPath = snapshot.toRepoPath(handler.fn.getSourceFile().path);
  if (repoPath === undefined) return undefined;
  if (handler.name !== undefined) return `file:${repoPath}#${handler.name}`;
  const label = inlineRegistrationLabel(registration, ast);
  const ordinal = acc.nextInlineHandlerOrdinal(repoPath, label);
  return `file:${repoPath}#${label}${ordinal === 1 ? "" : ` (${ordinal})`}`;
}

/**
 * The method and the route as written: a string's text, or for a template
 * with a substitution its leading text and a "${…}" marker. Neither depends on
 * where the registration sits.
 */
function inlineRegistrationLabel(registration: astns.CallExpression, ast: typeof astns): string {
  const callee = registration.expression as astns.PropertyAccessExpression;
  return `${callee.name.text} ${routeLabel(registration.arguments[0], ast)}`;
}

function routeLabel(route: astns.Expression, ast: typeof astns): string {
  if (ast.isTemplateExpression(route)) return `${route.head.text}\${…}`;
  return (route as astns.StringLiteral | astns.NoSubstitutionTemplateLiteral).text;
}
