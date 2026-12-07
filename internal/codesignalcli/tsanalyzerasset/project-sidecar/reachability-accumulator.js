import { KIND_POSSIBLE_CALL_REACHABILITY, } from "./protocol.js";
import { CONFIDENCE_RESOLVED_DIRECT, CONFIDENCE_SPECIFIER_MATCHED, REACHABILITY_ALGORITHM, REACHABILITY_BACKEND, } from "./reachability-registry.js";
export class ReachabilityAccumulator {
    callGraph = [];
    facts = [];
    diagnostics = [];
    seenSources;
    registrations = 0;
    searchedRegistrations = 0;
    undecidedRegistrations = 0;
    uncleanSources;
    factKeys;
    seenGapSites;
    inlineHandlerCounts = new Map();
    issuedSourceIds = new Map();
    specifierSources = new Set();
    constructor(seenSources, factKeys, seenGapSites, uncleanSources = new Set()) {
        this.seenSources = seenSources;
        this.uncleanSources = uncleanSources;
        this.factKeys = factKeys;
        this.seenGapSites = seenGapSites;
    }
    noteSource(sourceId) {
        if (this.seenSources.has(sourceId))
            return false;
        this.seenSources.add(sourceId);
        return true;
    }
    /**
     * The 1-based position of an inline handler among those registered under
     * the same label in the same file, in source order. Unlike a line number
     * it does not change when unrelated lines are added above the handler, so
     * the finding's semantic key survives an edit elsewhere in the file.
     */
    nextInlineHandlerOrdinal(repoPath, label) {
        const key = `${repoPath}#${label}`;
        const ordinal = (this.inlineHandlerCounts.get(key) ?? 0) + 1;
        this.inlineHandlerCounts.set(key, ordinal);
        return ordinal;
    }
    /** Notes that the registration this source was entered from was recognised by the origin of its receiver, so every fact from it
     * is specifier-matched whatever recognised its sink. */
    noteSpecifierSource(sourceId) {
        this.specifierSources.add(sourceId);
    }
    recordFact(sourceId, sinkId, sinkBySpecifier = false) {
        const factKey = `${sourceId}->${sinkId}`;
        if (this.factKeys.has(factKey))
            return;
        this.factKeys.add(factKey);
        this.callGraph.push({ from: sourceId, to: sinkId });
        this.facts.push({
            id: `reach:${factKey}@${REACHABILITY_ALGORITHM}`,
            kind: KIND_POSSIBLE_CALL_REACHABILITY,
            confidence: sinkBySpecifier || this.specifierSources.has(sourceId) ? CONFIDENCE_SPECIFIER_MATCHED : CONFIDENCE_RESOLVED_DIRECT,
            source: sourceId,
            sink: sinkId,
            path: [{ node_id: sourceId }, { node_id: sinkId }],
            algorithm_version: REACHABILITY_ALGORITHM,
            backend: REACHABILITY_BACKEND,
        });
    }
    /**
     * The source id for the handler declared at position, unique among the ids this run has issued: the id itself the first
     * time, and the id with " (k)" when another handler already holds it. A route is any string, so an inline handler's numbered
     * label can equal another route's, and a handler is never skipped as one already seen because its id was taken.
     */
    uniqueSourceId(id, position) {
        for (let k = 1;; k++) {
            const candidate = k === 1 ? id : `${id} (${k})`;
            const holder = this.issuedSourceIds.get(candidate);
            if (holder === undefined)
                this.issuedSourceIds.set(candidate, position);
            if (holder === undefined || holder === position)
                return candidate;
        }
    }
    /** Records one diagnostic per (code, packageName) for this walk, located at the first file that raised it. */
    recordPackageGap(code, message, packageName, sf, snapshot) {
        const key = `${code}|package:${packageName}`;
        if (this.seenGapSites.has(key))
            return;
        this.seenGapSites.add(key);
        this.diagnostics.push({ code, message, path: snapshot.toRepoPath(sf.path) });
    }
    recordUncleanSource(sourceId) {
        this.uncleanSources.add(sourceId);
    }
    recordUndecidedRegistration() {
        this.undecidedRegistrations += 1;
    }
    recordRegistration() {
        this.registrations += 1;
    }
    recordSearchedRegistration() {
        this.searchedRegistrations += 1;
    }
    /** Records a gap once per code, site and statement, so two different statements at one site, such as an unentered handler's
     * and a searched handler's dynamic import, are both kept. */
    recordGap(code, message, node, sf, snapshot) {
        const repoPath = snapshot.toRepoPath(sf.path);
        const site = siteOf(node, sf, snapshot);
        const key = `${code}|${site}|${message}`;
        if (this.seenGapSites.has(key))
            return;
        this.seenGapSites.add(key);
        this.diagnostics.push({ code, message, path: repoPath });
    }
}
/** The `file:line` where a node sits, in repository terms where the file belongs to the snapshot. */
export function siteOf(node, sf, snapshot) {
    const { line } = sf.getLineAndCharacterOfPosition(node.getStart(sf));
    return `${snapshot.toRepoPath(sf.path) ?? sf.fileName}:${line + 1}`;
}
//# sourceMappingURL=reachability-accumulator.js.map