import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import type { AstCompiler } from "./reachability-types.js";
import type { HandlerFunction } from "./reachability-walk.js";
import type { ProjectSnapshot } from "./vfs.js";

/**
 * Resolves handlerArg to the function whose body is searched: an inline
 * arrow or function expression is the handler itself; an identifier
 * resolves to the FunctionDeclaration it names, following one alias hop via
 * Checker.getAliasedSymbol when the identifier's symbol itself is an alias
 * (e.g. `import { h } from "./handlers"` -- the identifier's own
 * declaration is the ImportSpecifier, not the function).
 */
export function resolveHandlerFunction(handlerArg: astns.Expression, project: Project, compiler: AstCompiler): HandlerFunction | undefined {
  const { ast, symbolFlags } = compiler;
  if (ast.isArrowFunction(handlerArg) || ast.isFunctionExpression(handlerArg)) return handlerArg;
  if (!ast.isIdentifier(handlerArg)) return undefined;
  const symbol = project.checker.getSymbolAtLocation(handlerArg);
  if (!symbol) return undefined;
  const resolvedSymbol = (symbol.flags & symbolFlags.Alias) !== 0 ? project.checker.getAliasedSymbol(symbol) : symbol;
  const declNode = resolvedSymbol.declarations?.[0]?.resolve(project);
  return declNode && ast.isFunctionDeclaration(declNode) && declNode.name ? declNode : undefined;
}

/**
 * A named handler is identified by its name. An inline handler has none, so
 * it is identified by the registration it sits in -- method and route, plus
 * its position among inline handlers registered for the same route in the
 * file, which keeps them apart without tying the id to a line number. Both
 * keep the "file:<repo path>#<name>" shape the Go side parses.
 */
export function handlerSourceId(
  fn: HandlerFunction,
  registration: astns.CallExpression,
  snapshot: ProjectSnapshot,
  acc: ReachabilityAccumulator,
  ast: typeof astns,
): string | undefined {
  const repoPath = snapshot.toRepoPath(fn.getSourceFile().path);
  if (repoPath === undefined) return undefined;
  if (ast.isFunctionDeclaration(fn) && fn.name) return `file:${repoPath}#${fn.name.text}`;
  const label = inlineRegistrationLabel(registration);
  const ordinal = acc.nextInlineHandlerOrdinal(repoPath, label);
  return `file:${repoPath}#${label}${ordinal === 1 ? "" : ` (${ordinal})`}`;
}

function inlineRegistrationLabel(registration: astns.CallExpression): string {
  const callee = registration.expression as astns.PropertyAccessExpression;
  const route = registration.arguments[0] as astns.StringLiteral;
  return `${callee.name.text} ${route.text}`;
}
