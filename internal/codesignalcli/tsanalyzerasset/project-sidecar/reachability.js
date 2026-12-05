import { ReachabilityAccumulator } from "./reachability-accumulator.js";
import { canonicalizeCallGraph, canonicalizeReachabilityFacts } from "./reachability-canonical.js";
import { isRouteRegistrationCall, processRouteRegistration } from "./reachability-routes.js";
import { isUnenteredRegistrationCall } from "./reachability-unentered-registrations.js";
import { isTypeScriptSourcePath } from "./source-extensions.js";
export { canonicalizeCallGraph, canonicalizeReachabilityFacts };
/**
 * alreadyVisitedSources is seeded from every prior project's own walk in
 * this request, so a handler registered as a route from more than one
 * tsconfig project is walked exactly once -- without this,
 * ReachabilityAccumulator's factKeys/seenGapSites dedup only within a single
 * project's own walk, so the same handler walked again from a second
 * project would emit a second, duplicate ReachabilityFact/CallGraphEdgeFact
 * sharing the first one's ID, which
 * canonicalizeCallGraph/canonicalizeReachabilityFacts only sort, never
 * dedup. Absence of a fact is never a "verified safe" claim, only "not
 * found within this walk".
 */
export function extractReachabilityForProject(project, snapshot, alreadyVisited, alreadyVisitedSources, alreadyUncleanSources, compiler) {
    const acc = new ReachabilityAccumulator(new Set(alreadyVisitedSources), new Set(), new Set(), new Set(alreadyUncleanSources));
    const newlyVisitedPaths = [];
    const seen = new Set(alreadyVisited);
    for (const virtualPath of project.rootFiles) {
        const canonicalVirtual = snapshot.canonicalizeVirtualPath(virtualPath);
        const repoPath = snapshot.toRepoPath(virtualPath);
        if (repoPath === undefined)
            continue;
        if (!isTypeScriptSourcePath(repoPath))
            continue;
        if (seen.has(canonicalVirtual))
            continue;
        seen.add(canonicalVirtual);
        newlyVisitedPaths.push(canonicalVirtual);
        const sf = project.program.getSourceFile(virtualPath) ?? project.program.getSourceFile(canonicalVirtual);
        if (!sf)
            continue;
        collectRouteRegistrations(sf, project, snapshot, acc, compiler);
    }
    return {
        callGraph: acc.callGraph,
        facts: acc.facts,
        diagnostics: acc.diagnostics,
        newlyVisitedPaths,
        visitedSources: [...acc.seenSources],
        registrations: acc.registrations,
        searchedRegistrations: acc.searchedRegistrations,
        uncleanSources: [...acc.uncleanSources],
    };
}
function collectRouteRegistrations(sf, project, snapshot, acc, compiler) {
    const { ast } = compiler;
    const visit = (node) => {
        if (ast.isCallExpression(node) && isRouteRegistrationCall(node, project, compiler)) {
            processRouteRegistration(node, sf, project, snapshot, acc, compiler);
        }
        else if (ast.isCallExpression(node) && isUnenteredRegistrationCall(node, project, compiler)) {
            acc.recordRegistration();
        }
        node.forEachChild(visit);
    };
    visit(sf);
}
//# sourceMappingURL=reachability.js.map