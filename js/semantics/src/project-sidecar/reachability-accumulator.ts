import type * as astns from "typescript/unstable/ast";

import {
  KIND_POSSIBLE_CALL_REACHABILITY,
  type CallGraphEdgeFact,
  type Diagnostic,
  type ReachabilityFactWire,
} from "./protocol.js";
import {
  CONFIDENCE_RESOLVED_DIRECT,
  REACHABILITY_ALGORITHM,
  REACHABILITY_BACKEND,
} from "./reachability-registry.js";
import type { ProjectSnapshot } from "./vfs.js";

export class ReachabilityAccumulator {
  readonly callGraph: CallGraphEdgeFact[] = [];
  readonly facts: ReachabilityFactWire[] = [];
  readonly diagnostics: Diagnostic[] = [];
  readonly seenSources: Set<string>;
  private readonly factKeys: Set<string>;
  private readonly seenGapSites: Set<string>;
  private readonly searchedFiles = new Set<string>();

  constructor(seenSources: Set<string>, factKeys: Set<string>, seenGapSites: Set<string>) {
    this.seenSources = seenSources;
    this.factKeys = factKeys;
    this.seenGapSites = seenGapSites;
  }

  noteSource(sourceId: string): boolean {
    if (this.seenSources.has(sourceId)) return false;
    this.seenSources.add(sourceId);
    return true;
  }

  /** Whether path is new to the files scanned for code searched on a handler's behalf, noting it if so. */
  noteSearchedFile(path: string): boolean {
    if (this.searchedFiles.has(path)) return false;
    this.searchedFiles.add(path);
    return true;
  }

  recordFact(sourceId: string, sinkId: string): void {
    const factKey = `${sourceId}->${sinkId}`;
    if (this.factKeys.has(factKey)) return;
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

  /** Records a gap once per code, site and statement, so two different statements at one site, such as an unentered handler's
   * and a searched handler's dynamic import, are both kept. */
  recordGap(code: string, message: string, node: astns.Node, sf: astns.SourceFile, snapshot: ProjectSnapshot): void {
    const repoPath = snapshot.toRepoPath(sf.path);
    const site = siteOf(node, sf, snapshot);
    const key = `${code}|${site}|${message}`;
    if (this.seenGapSites.has(key)) return;
    this.seenGapSites.add(key);
    this.diagnostics.push({ code, message, path: repoPath });
  }
}

/** The `file:line` where a node sits, in repository terms where the file belongs to the snapshot. */
export function siteOf(node: astns.Node, sf: astns.SourceFile, snapshot: ProjectSnapshot): string {
  const { line } = sf.getLineAndCharacterOfPosition(node.getStart(sf));
  return `${snapshot.toRepoPath(sf.path) ?? sf.fileName}:${line + 1}`;
}
