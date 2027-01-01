import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";

import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import type { AstCompiler } from "./reachability-types.js";
import { classifyCalleeGap, dynamicImportBehind, gapDiagnosticInfo } from "./reachability-gaps.js";
import { recordSinkByOrigin } from "./reachability-origin-sink.js";
import { isUnfollowedLocalCallee, sinkIdForDeclaration } from "./reachability-sink.js";
import { recordUnmatchedSinkCall, unmatchedSinkClass } from "./reachability-unmatched-sink.js";
import { GAP_LOCAL_CALL_NOT_FOLLOWED } from "./reachability-registry.js";
import { DYNAMIC_IMPORT_IN_SEARCHED_CODE } from "./reachability-searched-imports.js";
import type { ProjectSnapshot } from "./vfs.js";

export type HandlerFunction = astns.FunctionDeclaration | astns.ArrowFunction | astns.FunctionExpression;

export function walkSourceForReachability(
  fn: HandlerFunction,
  sourceId: string,
  acc: ReachabilityAccumulator,
  snapshot: ProjectSnapshot,
  project: Project,
  compiler: AstCompiler,
): void {
  if (!fn.body) return;
  const { ast } = compiler;
  const sf = fn.getSourceFile();
  const visit = (node: astns.Node): void => {
    if (ast.isCallExpression(node)) {
      handleCallInSource(node, sourceId, sf, project, snapshot, acc, compiler);
    }
    node.forEachChild(visit);
  };
  visit(fn.body);
}

function handleCallInSource(
  call: astns.CallExpression,
  sourceId: string,
  sf: astns.SourceFile,
  project: Project,
  snapshot: ProjectSnapshot,
  acc: ReachabilityAccumulator,
  compiler: AstCompiler,
): void {
  const declNode = resolvedCallDeclaration(call, project);
  const sinkId = declNode ? sinkIdForDeclaration(declNode, compiler.ast) : undefined;
  if (sinkId) {
    acc.recordFact(sourceId, sinkId);
    return;
  }
  if (recordSinkByOrigin(call, sourceId, sf, project, snapshot, acc, compiler)) return;
  const gap = classifyCalleeGap(call, project, snapshot, compiler);
  if (gap) {
    const { code, message } = gapDiagnosticInfo(gap);
    acc.recordUncleanSource(sourceId);
    const behind = gap === "dynamic_import" ? dynamicImportBehind(call, project, compiler.ast) : undefined;
    if (behind) acc.recordGap(code, DYNAMIC_IMPORT_IN_SEARCHED_CODE, behind, behind.getSourceFile(), snapshot);
    else acc.recordGap(code, message, call, sf, snapshot);
    return;
  }
  if (declNode && isUnfollowedLocalCallee(declNode, snapshot, compiler.ast)) {
    acc.recordGap(
      GAP_LOCAL_CALL_NOT_FOLLOWED,
      "call target resolves to a function declared within this snapshot that this depth-1 walk does not follow further, so multi-hop reachability from here is unverified",
      call,
      sf,
      snapshot,
    );
    return;
  }
  const unmatchedSink = declNode ? unmatchedSinkClass(call, declNode, project, compiler) : undefined;
  if (unmatchedSink) {
    recordUnmatchedSinkCall(call, unmatchedSink, sf, snapshot, acc);
  }
}

function resolvedCallDeclaration(call: astns.CallExpression, project: Project): astns.Node | undefined {
  const signature = project.checker.getResolvedSignature(call);
  return signature?.declaration?.resolve(project);
}
