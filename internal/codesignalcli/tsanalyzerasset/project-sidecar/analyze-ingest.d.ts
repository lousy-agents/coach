import type { Project } from "typescript/unstable/sync";
import type { BaseUrl } from "./base-url.js";
import type { CompilerBundle } from "./analyze-types.js";
import type { CallGraphEdgeFact, Diagnostic, ImportEdgeFact, ReachabilityFactWire } from "./protocol.js";
import { type ProjectSnapshot } from "./vfs.js";
export declare class ProjectScan {
    readonly visited: Set<string>;
    readonly reachVisited: Set<string>;
    readonly reachSourcesVisited: Set<string>;
    readonly reachUncleanSources: Set<string>;
    readonly edges: ImportEdgeFact[];
    readonly callGraph: CallGraphEdgeFact[];
    readonly reachabilityFacts: ReachabilityFactWire[];
    readonly diagnostics: Diagnostic[];
    readonly seenConfigDiagnostics: Set<string>;
    private readonly baseUrl;
    complete: boolean;
    projectsProcessed: number;
    registrations: number;
    searchedRegistrations: number;
    constructor(visited: Set<string>, reachVisited: Set<string>, reachSourcesVisited: Set<string>, reachUncleanSources: Set<string>, edges: ImportEdgeFact[], callGraph: CallGraphEdgeFact[], reachabilityFacts: ReachabilityFactWire[], diagnostics: Diagnostic[], seenConfigDiagnostics: Set<string>, baseUrl: {
        baseUrls: ReadonlyMap<string, BaseUrl>;
        repositoryPaths: readonly string[];
    });
    /** The standard-library cause is one cause for the run, whichever project raised it first. */
    private hasRunLevelCause;
    timedOut(timeoutMs: number | undefined, projectCount: number): void;
    ingest(project: Project, snapshot: ProjectSnapshot, compiler: CompilerBundle): void;
}
export declare function busyWaitMs(ms: number): void;
//# sourceMappingURL=analyze-ingest.d.ts.map