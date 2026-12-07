import type * as astns from "typescript/unstable/ast";
import { type CallGraphEdgeFact, type Diagnostic, type ReachabilityFactWire } from "./protocol.js";
import type { ProjectSnapshot } from "./vfs.js";
export declare class ReachabilityAccumulator {
    readonly callGraph: CallGraphEdgeFact[];
    readonly facts: ReachabilityFactWire[];
    readonly diagnostics: Diagnostic[];
    readonly seenSources: Set<string>;
    registrations: number;
    searchedRegistrations: number;
    undecidedRegistrations: number;
    readonly uncleanSources: Set<string>;
    private readonly factKeys;
    private readonly seenGapSites;
    constructor(seenSources: Set<string>, factKeys: Set<string>, seenGapSites: Set<string>, uncleanSources?: Set<string>);
    noteSource(sourceId: string): boolean;
    recordFact(sourceId: string, sinkId: string): void;
    /** Records one diagnostic per (code, packageName) for this walk, located at the first file that raised it. */
    recordPackageGap(code: string, message: string, packageName: string, sf: astns.SourceFile, snapshot: ProjectSnapshot): void;
    recordUncleanSource(sourceId: string): void;
    recordUndecidedRegistration(): void;
    recordRegistration(): void;
    recordSearchedRegistration(): void;
    /** Records a gap once per code, site and statement, so two different statements at one site, such as an unentered handler's
     * and a searched handler's dynamic import, are both kept. */
    recordGap(code: string, message: string, node: astns.Node, sf: astns.SourceFile, snapshot: ProjectSnapshot): void;
}
/** The `file:line` where a node sits, in repository terms where the file belongs to the snapshot. */
export declare function siteOf(node: astns.Node, sf: astns.SourceFile, snapshot: ProjectSnapshot): string;
//# sourceMappingURL=reachability-accumulator.d.ts.map