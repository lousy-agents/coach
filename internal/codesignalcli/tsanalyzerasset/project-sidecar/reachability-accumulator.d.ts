import type * as astns from "typescript/unstable/ast";
import { type CallGraphEdgeFact, type Diagnostic, type ReachabilityFactWire } from "./protocol.js";
import type { ProjectSnapshot } from "./vfs.js";
export declare class ReachabilityAccumulator {
    readonly callGraph: CallGraphEdgeFact[];
    readonly facts: ReachabilityFactWire[];
    readonly diagnostics: Diagnostic[];
    readonly seenSources: Set<string>;
    private readonly factKeys;
    private readonly seenGapSites;
    private readonly inlineHandlerCounts;
    constructor(seenSources: Set<string>, factKeys: Set<string>, seenGapSites: Set<string>);
    noteSource(sourceId: string): boolean;
    /**
     * The 1-based position of an inline handler among those registered under
     * the same label in the same file, in source order. Unlike a line number
     * it does not change when unrelated lines are added above the handler, so
     * the finding's semantic key survives an edit elsewhere in the file.
     */
    nextInlineHandlerOrdinal(repoPath: string, label: string): number;
    recordFact(sourceId: string, sinkId: string): void;
    recordGap(code: string, message: string, node: astns.Node, sf: astns.SourceFile, snapshot: ProjectSnapshot): void;
}
/** The `file:line` where a node sits, in repository terms where the file belongs to the snapshot. */
export declare function siteOf(node: astns.Node, sf: astns.SourceFile, snapshot: ProjectSnapshot): string;
//# sourceMappingURL=reachability-accumulator.d.ts.map