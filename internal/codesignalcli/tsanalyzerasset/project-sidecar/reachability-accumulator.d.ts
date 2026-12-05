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
    private readonly searchedFiles;
    constructor(seenSources: Set<string>, factKeys: Set<string>, seenGapSites: Set<string>);
    noteSource(sourceId: string): boolean;
    /** Whether path is new to the files scanned for code searched on a handler's behalf, noting it if so. */
    noteSearchedFile(path: string): boolean;
    recordFact(sourceId: string, sinkId: string): void;
    /** Records a gap once per code, site and statement, so two different statements at one site, such as an unentered handler's
     * and a searched handler's dynamic import, are both kept. */
    recordGap(code: string, message: string, node: astns.Node, sf: astns.SourceFile, snapshot: ProjectSnapshot): void;
}
/** The `file:line` where a node sits, in repository terms where the file belongs to the snapshot. */
export declare function siteOf(node: astns.Node, sf: astns.SourceFile, snapshot: ProjectSnapshot): string;
//# sourceMappingURL=reachability-accumulator.d.ts.map