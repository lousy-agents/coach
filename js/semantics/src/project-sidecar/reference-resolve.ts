import { parseJsonc } from "./jsonc.js";
import type { Diagnostic } from "./protocol.js";

/** What one `references` entry means for the scan: the config to open next, a diagnostic to report, and whether the model can still be complete. */
export interface ReferenceOutcome {
  target?: string;
  diagnostic?: Diagnostic;
  incomplete: boolean;
}

export interface ReferenceScope {
  holds(path: string): boolean;
  inRoots(path: string): boolean;
}

export function judgeReference(config: string, reference: string, scope: ReferenceScope): ReferenceOutcome {
  const resolved = resolveReference(config, reference);
  if (resolved === undefined) {
    return { incomplete: true, diagnostic: { code: "ts_reference_outside_repository", path: config, message: `reference "${reference}" in ${config} points outside the repository, so it is not followed` } };
  }
  if (!scope.inRoots(resolved)) {
    return { incomplete: false, diagnostic: { code: "ts_reference_outside_roots", path: config, message: `reference "${reference}" in ${config} resolves to ${resolved}, which is outside the scanned roots, so it is not followed` } };
  }
  if (!scope.holds(resolved)) {
    return { incomplete: true, diagnostic: { code: "ts_reference_unresolved", path: config, message: `reference "${reference}" in ${config} resolves to ${resolved}, which is not in the scan` } };
  }
  return { incomplete: false, target: resolved };
}

export function referencesOf(contentB64: string | undefined): string[] {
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
  const joined = joinSegments(fromConfig.split("/").slice(0, -1), reference.replace(/\\/g, "/").split("/"));
  if (joined === undefined) return undefined;
  return /\.json$/i.test(reference) ? joined : `${joined === "" ? "" : `${joined}/`}tsconfig.json`;
}

export function joinSegments(directory: string[], segments: readonly string[]): string | undefined {
  const parts = [...directory];
  for (const segment of segments) {
    if (segment === "" || segment === ".") continue;
    if (segment !== "..") {
      parts.push(segment);
    } else if (parts.pop() === undefined) {
      return undefined;
    }
  }
  return parts.join("/");
}
