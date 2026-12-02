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
export declare function discoverProjectConfigs(files: readonly ProjectFile[], roots: readonly string[] | undefined): ConfigDiscovery;
export declare function normalizeRoot(root: string): string;
/** An empty root or "." matches every path (an unscoped request treats the whole repository as its root); not exercised by any current fixture. */
export declare function isWithinRoot(path: string, root: string): boolean;
//# sourceMappingURL=discover.d.ts.map