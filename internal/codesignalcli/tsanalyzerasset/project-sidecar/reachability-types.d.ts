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
    /** The route registrations every handler of which the search entered. */
    registrations: number;
    searchedRegistrations: number;
    /** The sources whose walk met a gap that is not the depth bound, so a registration of one is not counted as searched. */
    uncleanSources: string[];
}
//# sourceMappingURL=reachability-types.d.ts.map