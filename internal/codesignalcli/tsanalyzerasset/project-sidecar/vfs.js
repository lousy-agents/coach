import { isRecord, mirrorInSnapshotPackages } from "./vfs-package-mirror.js";
import { fromVirtualPath, toVirtualPath } from "./vfs-paths.js";
export { isRecord };
export { fromVirtualPath, toVirtualPath, VIRTUAL_ROOT } from "./vfs-paths.js";
export function buildProjectSnapshot(files, confineFileSystem, listingPaths = [], readStandardLibrary = () => null) {
    const inventory = indexSnapshotFiles(files);
    const packages = mirrorInSnapshotPackages(files, inventory.contentByPath);
    const record = { ...listingStubs(listingPaths), ...inventory.record, ...packages.mirrorRecord };
    return {
        fs: confineFileSystem(record, readStandardLibrary),
        nonMirrorVirtualPaths: inventory.nonMirrorVirtualPaths,
        packagesByName: packages.packagesByName,
        ...pathCanonicalizers(inventory.originalByLower, packages.mirrorToOriginal, packages.mirrorByLower),
    };
}
/**
 * An empty file for each path the request only names. It lets a tsconfig's include list the file, and nothing else: it
 * is in neither the inventory nor the packages, so resolution sees what it saw before the file was named.
 */
function listingStubs(listingPaths) {
    const stubs = {};
    for (const path of listingPaths)
        stubs[toVirtualPath(path)] = "";
    return stubs;
}
function indexSnapshotFiles(files) {
    const record = {};
    const nonMirrorVirtualPaths = new Set();
    const contentByPath = new Map();
    const originalByLower = new Map();
    for (const f of files) {
        const content = Buffer.from(f.content_b64, "base64").toString("utf8");
        const vpath = toVirtualPath(f.path);
        record[vpath] = content;
        nonMirrorVirtualPaths.add(vpath);
        originalByLower.set(vpath.toLowerCase(), vpath);
        contentByPath.set(f.path, content);
    }
    return { record, nonMirrorVirtualPaths, contentByPath, originalByLower };
}
// Confines snapshot content reads and directory listings. fileExists is
// not overridden: createVirtualFileSystem already returns boolean false
// for paths outside the snapshot, and tsgo's native server still host-
// stats for compiler-package lookups. Wrapping fileExists does not
// demonstrate AC-RUN-3.
//
// The one read answered from outside the snapshot is a standard library
// declaration file, by readStandardLibrary: the compiler asks the host for
// them, and a checker refused them types Array, Promise and Function as
// nothing.
export function confinedBy(createVirtualFileSystem) {
    return (record, readStandardLibrary) => confinedFileSystem(record, createVirtualFileSystem, readStandardLibrary);
}
function confinedFileSystem(record, createVirtualFileSystem, readStandardLibrary) {
    const base = createVirtualFileSystem(record);
    return {
        ...base,
        readFile: (fileName) => {
            const result = base.readFile ? base.readFile(fileName) : undefined;
            // Explicit null (not undefined) on a miss — undefined falls through
            // to the real filesystem and breaks snapshot confinement.
            return result === undefined ? readStandardLibrary(fileName) : result;
        },
        getAccessibleEntries: (directoryName) => {
            const result = base.getAccessibleEntries ? base.getAccessibleEntries(directoryName) : undefined;
            return result === undefined ? { files: [], directories: [] } : result;
        },
    };
}
function pathCanonicalizers(originalByLower, mirrorToOriginal, mirrorByLower) {
    const unmirror = (virtualPath) => {
        return mirrorToOriginal.get(virtualPath) ?? mirrorByLower.get(virtualPath.toLowerCase()) ?? virtualPath;
    };
    const canonicalizeVirtualPath = (virtualPath) => {
        const unmirrored = unmirror(virtualPath);
        return originalByLower.get(unmirrored.toLowerCase()) ?? unmirrored;
    };
    const toRepoPath = (virtualPath) => {
        return fromVirtualPath(canonicalizeVirtualPath(virtualPath));
    };
    return { unmirror, canonicalizeVirtualPath, toRepoPath };
}
//# sourceMappingURL=vfs.js.map