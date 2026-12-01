import { findExtendsCycles, type ExtendsCycles } from "./extends-cycles.js";
import { cycleDiagnostics } from "./reference-cycles.js";
import { judgeReference, referencesOf, type ReferenceScope } from "./reference-resolve.js";
import type { Diagnostic, ProjectFile } from "./protocol.js";

/** The tsconfig files a scan opens as projects, and what following their `references` found on the way (#628). */
export interface ConfigDiscovery {
  paths: string[];
  diagnostics: Diagnostic[];
  /** False when a reference that should have been followed could not be: it did not resolve, or it left the repository. */
  complete: boolean;
}

interface OpenedConfig {
  followed: string[];
  diagnostics: Diagnostic[];
  incomplete: boolean;
}

/**
 * Finds the configs to open: every `tsconfig.json` under a root, plus every config those reference, and so on. A
 * reference to a directory is that directory's `tsconfig.json`; a reference to a file is used as written. References
 * are read from each config's own text and are not inherited through `extends`. Each config is opened once, in sorted
 * path order. A reference to a config the request does not hold is named and not followed: one that is inside the
 * repository but outside the roots is only informational (the roots decide what a scan reads), one that does not
 * resolve inside the roots, or that leaves the repository, makes the scan incomplete.
 */
export function discoverProjectConfigs(files: readonly ProjectFile[], roots: readonly string[] | undefined): ConfigDiscovery {
  const scopedRoots = roots && roots.length > 0 ? roots.map(normalizeRoot) : undefined;
  const contentByPath = new Map(files.map((f) => [f.path, f.content_b64] as const));
  const scope: ReferenceScope = {
    holds: (path) => contentByPath.has(path),
    inRoots: (path) => !scopedRoots || scopedRoots.some((root) => isWithinRoot(path, root)),
  };
  const opened = new Set<string>();
  const graph = new Map<string, string[]>();
  const diagnostics: Diagnostic[] = [];
  let complete = true;

  let pending = [...contentByPath.keys()].filter((path) => basename(path) === "tsconfig.json" && scope.inRoots(path)).sort();
  while (pending.length > 0) {
    const next = new Set<string>();
    for (const config of pending) {
      if (opened.has(config)) continue;
      opened.add(config);
      const result = openConfig(config, contentByPath.get(config), scope);
      diagnostics.push(...result.diagnostics);
      complete = complete && !result.incomplete;
      graph.set(config, result.followed);
      for (const target of result.followed) next.add(target);
    }
    pending = [...next].filter((path) => !opened.has(path)).sort();
  }

  diagnostics.push(...cycleDiagnostics(graph));
  const extendsCycles = findExtendsCycles([...opened], contentByPath, graph);
  return withoutBlocked({ paths: [...opened], diagnostics, complete }, extendsCycles);
}

/** Drops the configs an extends cycle blocks from what is opened, and reports each cycle. */
function withoutBlocked(discovery: ConfigDiscovery, cycles: ExtendsCycles): ConfigDiscovery {
  return {
    paths: discovery.paths.filter((path) => !cycles.blocked.has(path)).sort(),
    diagnostics: [...discovery.diagnostics, ...cycles.diagnostics],
    complete: discovery.complete && cycles.diagnostics.length === 0,
  };
}

/** Reads one config's references: the configs the scan follows, what to report, and whether the model can still be complete. */
function openConfig(config: string, contentB64: string | undefined, scope: ReferenceScope): OpenedConfig {
  const result: OpenedConfig = { followed: [], diagnostics: [], incomplete: false };
  for (const reference of referencesOf(contentB64)) {
    const outcome = judgeReference(config, reference, scope);
    if (outcome.diagnostic) result.diagnostics.push(outcome.diagnostic);
    if (outcome.incomplete) result.incomplete = true;
    if (outcome.target !== undefined) result.followed.push(outcome.target);
  }
  return result;
}

function basename(p: string): string {
  const idx = p.lastIndexOf("/");
  return idx === -1 ? p : p.slice(idx + 1);
}

export function normalizeRoot(root: string): string {
  return root.replace(/^\.\/+/, "").replace(/\/+$/, "");
}

/** An empty root or "." matches every path (an unscoped request treats the whole repository as its root); not exercised by any current fixture. */
export function isWithinRoot(path: string, root: string): boolean {
  if (root === "" || root === ".") return true;
  return path === root || path.startsWith(`${root}/`);
}
