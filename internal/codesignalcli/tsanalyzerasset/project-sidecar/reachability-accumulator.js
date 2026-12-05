import { KIND_POSSIBLE_CALL_REACHABILITY, } from "./protocol.js";
import { CONFIDENCE_RESOLVED_DIRECT, REACHABILITY_ALGORITHM, REACHABILITY_BACKEND, } from "./reachability-registry.js";
export class ReachabilityAccumulator {
    callGraph = [];
    facts = [];
    diagnostics = [];
    seenSources;
    factKeys;
    seenGapSites;
    inlineHandlerCounts = new Map();
    constructor(seenSources, factKeys, seenGapSites) {
        this.seenSources = seenSources;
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
    recordGap(code, message, node, sf, snapshot) {
        const repoPath = snapshot.toRepoPath(sf.path);
        const site = siteOf(node, sf, snapshot);
        const key = `${code}|${site}`;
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