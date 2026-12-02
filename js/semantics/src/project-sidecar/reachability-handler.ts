import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import type { AstCompiler } from "./reachability-types.js";
import type { RegistrationShape } from "./reachability-registration.js";
import type { HandlerFunction } from "./reachability-walk.js";
import type { ProjectSnapshot } from "./vfs.js";

/**
 * Resolves handlerArg to the function whose body is searched: an inline
 * arrow or function expression, or a method written in an options object, is the handler itself; an identifier
 * resolves to the FunctionDeclaration it names, following one alias hop via
 * Checker.getAliasedSymbol when the identifier's symbol itself is an alias
 * (e.g. `import { h } from "./handlers"` -- the identifier's own
 * declaration is the ImportSpecifier, not the function).
 */
export function resolveHandlerFunction(handlerArg: astns.Node, project: Project, compiler: AstCompiler): HandlerFunction | undefined {
  const { ast, symbolFlags } = compiler;
  if (ast.isArrowFunction(handlerArg) || ast.isFunctionExpression(handlerArg) || ast.isMethodDeclaration(handlerArg)) return handlerArg;
  const symbol = referencedSymbol(handlerArg, project, ast);
  if (!symbol) return undefined;
  const resolvedSymbol = (symbol.flags & symbolFlags.Alias) !== 0 ? project.checker.getAliasedSymbol(symbol) : symbol;
  const declNode = resolvedSymbol.declarations?.[0]?.resolve(project);
  return declNode && ast.isFunctionDeclaration(declNode) && declNode.name ? declNode : undefined;
}

/**
 * The symbol a handler argument names: an identifier's own, or, for a shorthand property of an options object
 * (`{ handler }`), the symbol of the variable the shorthand refers to and not of the property it creates.
 */
function referencedSymbol(node: astns.Node, project: Project, ast: typeof astns) {
  if (ast.isShorthandPropertyAssignment(node)) return project.checker.getShorthandAssignmentValueSymbol(node);
  return ast.isIdentifier(node) ? project.checker.getSymbolAtLocation(node) : undefined;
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
  registration: RegistrationShape,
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

function inlineRegistrationLabel(registration: RegistrationShape): string {
  return `${registration.callee.name.text} ${registration.route}`.trimEnd();
}
