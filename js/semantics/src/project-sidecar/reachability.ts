import type { Project } from "typescript/unstable/sync";

import { ReachabilityAccumulator } from "./reachability-accumulator.js";
import { canonicalizeCallGraph, canonicalizeReachabilityFacts } from "./reachability-canonical.js";
import { recordUnavailableFrameworkTypes } from "./reachability-framework-types.js";
import { GAP_STANDARD_LIBRARY } from "./reachability-registry.js";
import { collectRouteRegistrations } from "./reachability-route-collection.js";
import type { AstCompiler, ReachabilityExtractionResult } from "./reachability-types.js";
import { isTypeScriptSourcePath } from "./source-extensions.js";
import type { ProjectSnapshot } from "./vfs.js";

export { canonicalizeCallGraph, canonicalizeReachabilityFacts };
export type { AstCompiler, ReachabilityExtractionResult };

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
export function extractReachabilityForProject(
  project: Project,
  snapshot: ProjectSnapshot,
  alreadyVisited: ReadonlySet<string>,
  alreadyVisitedSources: ReadonlySet<string>,
  alreadyUncleanSources: ReadonlySet<string>,
  compiler: AstCompiler,
): ReachabilityExtractionResult {
  const acc = new ReachabilityAccumulator(new Set(alreadyVisitedSources), new Set(), new Set(), new Set(alreadyUncleanSources));
  const newlyVisitedPaths: string[] = [];
  const seen = new Set(alreadyVisited);

  for (const virtualPath of project.rootFiles) {
    const canonicalVirtual = snapshot.canonicalizeVirtualPath(virtualPath);
    const repoPath = snapshot.toRepoPath(virtualPath);
    if (repoPath === undefined) continue;
    if (!isTypeScriptSourcePath(repoPath)) continue;
    if (seen.has(canonicalVirtual)) continue;
    seen.add(canonicalVirtual);
    newlyVisitedPaths.push(canonicalVirtual);

    const sf = project.program.getSourceFile(virtualPath) ?? project.program.getSourceFile(canonicalVirtual);
    if (!sf) continue;
    recordUnavailableFrameworkTypes(sf, project, snapshot, acc, compiler);
    collectRouteRegistrations(sf, project, snapshot, acc, compiler);
  }

  if (acc.undecidedRegistrations > 0 && lacksStandardLibrary(project)) acc.diagnostics.push({ code: GAP_STANDARD_LIBRARY, message: STANDARD_LIBRARY_MESSAGE });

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

const STANDARD_LIBRARY_MESSAGE = "standard library types were not available, so route handler forms that depend on them were not judged";

/** The checker reports one global diagnostic, code 2318, for each global type it cannot find; Array is among them with no library. */
const CANNOT_FIND_GLOBAL_TYPE = 2318;

function lacksStandardLibrary(project: Project): boolean {
  return project.program.getGlobalDiagnostics().some((diagnostic) => diagnostic.code === CANNOT_FIND_GLOBAL_TYPE);
}
