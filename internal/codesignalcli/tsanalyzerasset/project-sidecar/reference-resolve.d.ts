import type { Diagnostic } from "./protocol.js";
/** What one `references` entry means for the scan: the config to open next, a diagnostic to report, and whether the model can still be complete. */
export interface ReferenceOutcome {
    target?: string;
    diagnostic?: Diagnostic;
    incomplete: boolean;
}
export interface ReferenceScope {
    holds(path: string): boolean;
    inRoots(path: string): boolean;
}
export declare function judgeReference(config: string, reference: string, scope: ReferenceScope): ReferenceOutcome;
export declare function referencesOf(contentB64: string | undefined): string[];
export declare function joinSegments(directory: string[], segments: readonly string[]): string | undefined;
//# sourceMappingURL=reference-resolve.d.ts.map