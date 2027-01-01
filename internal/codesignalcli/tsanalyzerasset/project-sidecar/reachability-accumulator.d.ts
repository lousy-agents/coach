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
    private readonly inlineHandlerCounts;
    private readonly issuedSourceIds;
    private readonly specifierSources;
    constructor(seenSources: Set<string>, factKeys: Set<string>, seenGapSites: Set<string>, uncleanSources?: Set<string>);
    noteSource(sourceId: string): boolean;
    /**
     * The 1-based position of an inline handler among those registered under
     * the same label in the same file, in source order. Unlike a line number
     * it does not change when unrelated lines are added above the handler, so
     * the finding's semantic key survives an edit elsewhere in the file.
     */
    nextInlineHandlerOrdinal(repoPath: string, label: string): number;
    /** Notes that the registration this source was entered from was recognised by the origin of its receiver, so every fact from it
     * is specifier-matched whatever recognised its sink. */
    noteSpecifierSource(sourceId: string): void;
    recordFact(sourceId: string, sinkId: string, sinkBySpecifier?: boolean): void;
    /**
     * The source id for the handler declared at position, unique among the ids this run has issued: the id itself the first
     * time, and the id with " (k)" when another handler already holds it. A route is any string, so an inline handler's numbered
     * label can equal another route's, and a handler is never skipped as one already seen because its id was taken.
     */
    uniqueSourceId(id: string, position: number): string;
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