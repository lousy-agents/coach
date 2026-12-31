import type { StartSession } from "./compiler-session.js";
import type { CallGraphEdgeFact, Coverage, ImportEdgeFact, ProjectFile, ReachabilityFactWire, RootScopeFact } from "./protocol.js";
import type { ConfineFileSystem } from "./vfs.js";
export interface CompilerBundle {
    startSession: StartSession;
    confineFileSystem: ConfineFileSystem;
    symbolFlags: typeof import("typescript/unstable/sync").SymbolFlags;
    signatureKind: typeof import("typescript/unstable/sync").SignatureKind;
    typeFlags: typeof import("typescript/unstable/sync").TypeFlags;
    ast: typeof import("typescript/unstable/ast");
}
/** Thrown only for genuine backend-startup failures (e.g. the bundled native tsgo binary failing to spawn); main.ts turns this into a Response.Error rather than crashing the process. */
export declare class SidecarBackendError extends Error {
}
export interface AnalyzeOptions {
    files: readonly ProjectFile[];
    listingPaths?: readonly string[];
    roots?: readonly string[];
    timeoutMs?: number;
    /** Test-only: injects a fixed synchronous delay before processing each
     * discovered tsconfig project, so timeout_ms self-enforcement can be
     * exercised deterministically without depending on a genuinely slow
     * TypeScript analysis. Must never be set outside tests (see main.ts's
     * COACH_TS_SIDECAR_TEST_DELAY_MS gate). */
    testDelayMsPerProject?: number;
    compiler: CompilerBundle;
    tsserverPath: string;
}
export interface AnalyzeResult {
    edges: ImportEdgeFact[];
    callGraph: CallGraphEdgeFact[];
    reachabilityFacts: ReachabilityFactWire[];
    coverage: Coverage;
    rootScopes?: RootScopeFact[];
}
//# sourceMappingURL=analyze-types.d.ts.map