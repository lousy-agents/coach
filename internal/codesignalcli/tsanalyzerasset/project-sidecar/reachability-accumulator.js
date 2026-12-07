import { KIND_POSSIBLE_CALL_REACHABILITY, } from "./protocol.js";
import { CONFIDENCE_RESOLVED_DIRECT, REACHABILITY_ALGORITHM, REACHABILITY_BACKEND, } from "./reachability-registry.js";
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
    recordFact(sourceId, sinkId) {
        const factKey = `${sourceId}->${sinkId}`;
        if (this.factKeys.has(factKey))
            return;
        this.factKeys.add(factKey);
        this.callGraph.push({ from: sourceId, to: sinkId });
        this.facts.push({
            id: `reach:${factKey}@${REACHABILITY_ALGORITHM}`,
            kind: KIND_POSSIBLE_CALL_REACHABILITY,
            confidence: CONFIDENCE_RESOLVED_DIRECT,
            source: sourceId,
            sink: sinkId,
            path: [{ node_id: sourceId }, { node_id: sinkId }],
            algorithm_version: REACHABILITY_ALGORITHM,
            backend: REACHABILITY_BACKEND,
        });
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