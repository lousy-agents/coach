/**
 * All virtual paths live under this synthetic absolute root, disjoint from
 * any real filesystem path, so tsgo's absolute-path-based module
 * resolution always operates purely inside the request's snapshot.
 */
export const VIRTUAL_ROOT = "/coach-snapshot";

export function toVirtualPath(repoRelativePath: string): string {
  const normalized = repoRelativePath.replace(/\\/g, "/").replace(/^\.\/+/, "").replace(/^\/+/, "");
  return `${VIRTUAL_ROOT}/${normalized}`;
}

export function fromVirtualPath(virtualPath: string): string | undefined {
  const prefix = `${VIRTUAL_ROOT}/`;
  return virtualPath.startsWith(prefix) ? virtualPath.slice(prefix.length) : undefined;
}

export function basename(p: string): string {
  const idx = p.lastIndexOf("/");
  return idx === -1 ? p : p.slice(idx + 1);
}

export function dirnameRepo(p: string): string {
  const idx = p.lastIndexOf("/");
  return idx === -1 ? "" : p.slice(0, idx);
}
