import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import { GAP_UNMATCHED_SINK_CALL, REACHABILITY_SINK_CLASSES } from "./reachability-registry.js";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";

/**
 * The registry sink class a resolved call looks like a sink of, when the registry did not match its declaration: the call
 * names one of the class's sink methods, and the value it starts from has that class's type. A generated Prisma client
 * declares findMany on a delegate interface reached through a getter, which the registry's class-method match does not
 * see, so without this the call would be dropped with nothing said.
 */
export function unmatchedSinkClass(call: astns.CallExpression, project: Project, compiler: AstCompiler): string | undefined {
  const { ast } = compiler;
  if (!ast.isPropertyAccessExpression(call.expression) || !ast.isIdentifier(call.expression.name)) return undefined;
  const method = call.expression.name.text;
  const root = rootIdentifier(call.expression, ast);
  if (!root) return undefined;
  const typeName = project.checker.getTypeAtLocation(root)?.getSymbol()?.name;
  return REACHABILITY_SINK_CLASSES.find((sink) => sink.className === typeName && sink.methods.has(method))?.className;
}

function rootIdentifier(expr: astns.Expression, ast: typeof astns): astns.Identifier | undefined {
  let cur: astns.Expression = expr;
  while (ast.isPropertyAccessExpression(cur)) cur = cur.expression;
  return ast.isIdentifier(cur) ? cur : undefined;
}

export function recordUnmatchedSinkCall(
  call: astns.CallExpression,
  className: string,
  sf: astns.SourceFile,
  snapshot: ProjectSnapshot,
  acc: ReachabilityAccumulator,
): void {
  const file = snapshot.toRepoPath(sf.path) ?? sf.fileName;
  const line = sf.getLineAndCharacterOfPosition(call.getStart(sf)).line + 1;
  acc.recordGap(
    GAP_UNMATCHED_SINK_CALL,
    `${file}: ${call.expression.getText(sf)} at line ${line} calls a ${className} method whose declaration the data-layer registry does not recognise, so it was not searched as a data-layer call`,
    call,
    sf,
    snapshot,
  );
}
