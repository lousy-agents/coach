import { parseJsonc } from "./jsonc.js";
import type { Diagnostic, ProjectFile } from "./protocol.js";

/** The tsconfig files a scan opens as projects, and what following their `references` found on the way (#628). */
export interface ConfigDiscovery {
  paths: string[];
  diagnostics: Diagnostic[];
  /** False when a reference that should have been followed could not be: it did not resolve, or it left the repository. */
  complete: boolean;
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
  const inRoots = (path: string): boolean => !scopedRoots || scopedRoots.some((root) => isWithinRoot(path, root));
  const contentByPath = new Map(files.map((f) => [f.path, f.content_b64] as const));

  const opened = new Set<string>();
  const graph = new Map<string, string[]>();
  const diagnostics: Diagnostic[] = [];
  let complete = true;
  let pending = [...contentByPath.keys()].filter((path) => basename(path) === "tsconfig.json" && inRoots(path)).sort();

  while (pending.length > 0) {
    const next = new Set<string>();
    for (const config of pending) {
      if (opened.has(config)) continue;
      opened.add(config);
      const targets: string[] = [];
      for (const reference of referencesOf(contentByPath.get(config))) {
        const resolved = resolveReference(config, reference);
        if (resolved === undefined) {
          complete = false;
          diagnostics.push({ code: "ts_reference_outside_repository", path: config, message: `reference "${reference}" in ${config} points outside the repository, so it is not followed` });
        } else if (contentByPath.has(resolved) && inRoots(resolved)) {
          targets.push(resolved);
          next.add(resolved);
        } else if (!inRoots(resolved)) {
          diagnostics.push({ code: "ts_reference_outside_roots", path: config, message: `reference "${reference}" in ${config} resolves to ${resolved}, which is outside the scanned roots, so it is not followed` });
        } else {
          complete = false;
          diagnostics.push({ code: "ts_reference_unresolved", path: config, message: `reference "${reference}" in ${config} resolves to ${resolved}, which is not in the scan` });
        }
      }
      graph.set(config, targets);
    }
    pending = [...next].filter((path) => !opened.has(path)).sort();
  }

  diagnostics.push(...cycleDiagnostics(graph));
  return { paths: [...opened].sort(), diagnostics, complete };
}

function referencesOf(contentB64: string | undefined): string[] {
  if (contentB64 === undefined) return [];
  const references = parseJsonc(Buffer.from(contentB64, "base64").toString("utf8"))?.references;
  if (!Array.isArray(references)) return [];
  return references.flatMap((entry: unknown) => {
    const path = typeof entry === "object" && entry !== null ? (entry as { path?: unknown }).path : undefined;
    return typeof path === "string" && path !== "" ? [path] : [];
  });
}

/** The repository-relative config a reference names, or undefined when it leaves the repository. */
function resolveReference(fromConfig: string, reference: string): string | undefined {
  if (reference.startsWith("/") || /^[A-Za-z]:[\\/]/.test(reference)) return undefined;
  const parts = fromConfig.split("/").slice(0, -1);
  for (const segment of reference.replace(/\\/g, "/").split("/")) {
    if (segment === "" || segment === ".") continue;
    if (segment === "..") {
      if (parts.length === 0) return undefined;
      parts.pop();
    } else {
      parts.push(segment);
    }
  }
  const resolved = parts.join("/");
  return /\.json$/i.test(reference) ? resolved : `${resolved === "" ? "" : `${resolved}/`}tsconfig.json`;
}

/** One diagnostic for each config that references a config on the path that leads to it, in sorted order. */
function cycleDiagnostics(graph: ReadonlyMap<string, string[]>): Diagnostic[] {
  const diagnostics: Diagnostic[] = [];
  const done = new Set<string>();
  const onPath = new Set<string>();
  const visit = (config: string): void => {
    onPath.add(config);
    for (const target of graph.get(config) ?? []) {
      if (onPath.has(target)) {
        diagnostics.push({ code: "ts_reference_cycle", path: config, message: `${config} references ${target}, which references it back; each config is opened once` });
      } else if (!done.has(target)) {
        visit(target);
      }
    }
    onPath.delete(config);
    done.add(config);
  };
  for (const config of [...graph.keys()].sort()) if (!done.has(config)) visit(config);
  return diagnostics;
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
