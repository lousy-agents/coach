/**
 * All virtual paths live under this synthetic absolute root, disjoint from
 * any real filesystem path, so tsgo's absolute-path-based module
 * resolution always operates purely inside the request's snapshot.
 */
export declare const VIRTUAL_ROOT = "/coach-snapshot";
export declare function toVirtualPath(repoRelativePath: string): string;
export declare function fromVirtualPath(virtualPath: string): string | undefined;
export declare function basename(p: string): string;
export declare function dirnameRepo(p: string): string;
//# sourceMappingURL=vfs-paths.d.ts.map