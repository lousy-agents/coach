import { isDynamicImport } from "./reachability-dynamic.js";
import { classifyCalleeGap, dynamicImportBehind, gapDiagnosticInfo } from "./reachability-gaps.js";
import { isUnfollowedLocalCallee, sinkIdForDeclaration } from "./reachability-sink.js";
import { GAP_DYNAMIC_IMPORT, GAP_LOCAL_CALL_NOT_FOLLOWED } from "./reachability-registry.js";
/** A dynamic import() in a searched handler loads a module whose top level runs there, and the search does not follow it. */
const DYNAMIC_IMPORT_NOT_FOLLOWED = "a dynamic import() in a searched handler is not followed, so the module it loads, and any call through it, is not searched";
export function walkSourceForReachability(fn, sourceId, acc, snapshot, project, compiler) {
    if (!fn.body)
        return;
    const { ast } = compiler;
    const sf = fn.getSourceFile();
    const visit = (node) => {
        if (isDynamicImport(node, ast)) {
            acc.recordGap(GAP_DYNAMIC_IMPORT, DYNAMIC_IMPORT_NOT_FOLLOWED, node, sf, snapshot);
        }
        else if (ast.isCallExpression(node)) {
            handleCallInSource(node, sourceId, sf, project, snapshot, acc, compiler);
        }
        node.forEachChild(visit);
    };
    visit(fn.body);
}
function handleCallInSource(call, sourceId, sf, project, snapshot, acc, compiler) {
    const declNode = resolvedCallDeclaration(call, project);
    const sinkId = declNode ? sinkIdForDeclaration(declNode, compiler.ast) : undefined;
    if (sinkId) {
        acc.recordFact(sourceId, sinkId);
        return;
    }
    const gap = classifyCalleeGap(call, project, snapshot, compiler);
    if (gap) {
        const { code, message } = gapDiagnosticInfo(gap);
        const behind = gap === "dynamic_import" ? dynamicImportBehind(call, project, compiler.ast) : undefined;
        acc.recordGap(code, message, behind?.getSourceFile() === sf ? behind : call, sf, snapshot);
        return;
    }
    if (declNode && isUnfollowedLocalCallee(declNode, snapshot, compiler.ast)) {
        acc.recordGap(GAP_LOCAL_CALL_NOT_FOLLOWED, "call target resolves to a function declared within this snapshot that this depth-1 walk does not follow further, so multi-hop reachability from here is unverified", call, sf, snapshot);
    }
}
function resolvedCallDeclaration(call, project) {
    const signature = project.checker.getResolvedSignature(call);
    return signature?.declaration?.resolve(project);
}
//# sourceMappingURL=reachability-walk.js.map