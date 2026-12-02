import type * as astns from "typescript/unstable/ast";
import type { SignatureKind, SymbolFlags, TypeFlags } from "typescript/unstable/sync";
import type { CallGraphEdgeFact, Diagnostic, ReachabilityFactWire } from "./protocol.js";
export interface AstCompiler {
    ast: typeof astns;
    symbolFlags: typeof SymbolFlags;
    signatureKind: typeof SignatureKind;
    typeFlags: typeof TypeFlags;
}
export interface ReachabilityExtractionResult {
    callGraph: CallGraphEdgeFact[];
    facts: ReachabilityFactWire[];
    diagnostics: Diagnostic[];
    newlyVisitedPaths: string[];
    visitedSources: string[];
}
//# sourceMappingURL=reachability-types.d.ts.map