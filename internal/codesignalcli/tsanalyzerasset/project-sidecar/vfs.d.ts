import type { FileSystem } from "typescript/unstable/fs";
import type { ProjectFile } from "./protocol.js";
import { isRecord, type PackageJsonInfo } from "./vfs-package-mirror.js";
export { isRecord, type PackageJsonInfo };
export { fromVirtualPath, toVirtualPath, VIRTUAL_ROOT } from "./vfs-paths.js";
type CreateVirtualFileSystem = typeof import("typescript/unstable/fs").createVirtualFileSystem;
/** Builds the filesystem a compiler reads a snapshot through. */
export type ConfineFileSystem = (record: Record<string, string>, readStandardLibrary: (fileName: string) => string | null) => FileSystem;
export interface ProjectSnapshot {
    fs: FileSystem;
    nonMirrorVirtualPaths: ReadonlySet<string>;
    packagesByName: ReadonlyMap<string, PackageJsonInfo>;
    unmirror(virtualPath: string): string;
    /**
     * Rewrites a virtual path (mirror or original, any casing) to the
     * exact-cased original snapshot virtual path when one exists. On
     * case-insensitive hosts, TS's checker lowercases declaration paths;
     * stable `file:` IDs must still match the request inventory byte-for-byte.
     */
    canonicalizeVirtualPath(virtualPath: string): string;
    toRepoPath(virtualPath: string): string | undefined;
}
export declare function buildProjectSnapshot(files: readonly ProjectFile[], confineFileSystem: ConfineFileSystem, listingPaths?: readonly string[], readStandardLibrary?: (fileName: string) => string | null): ProjectSnapshot;
export declare function confinedBy(createVirtualFileSystem: CreateVirtualFileSystem): ConfineFileSystem;
//# sourceMappingURL=vfs.d.ts.map