import { declaredDependencyNames } from "./established-packages.js";
import { isRecord, mirrorInSnapshotPackages, tryParseJson } from "./vfs-package-mirror.js";
import { basename, dirnameRepo, fromVirtualPath, toVirtualPath } from "./vfs-paths.js";
export { isRecord };
export { fromVirtualPath, toVirtualPath, VIRTUAL_ROOT } from "./vfs-paths.js";
export function buildProjectSnapshot(files, createVirtualFileSystem, listingPaths = []) {
    const inventory = indexSnapshotFiles(files);
    const packages = mirrorInSnapshotPackages(files, inventory.contentByPath);
    const record = { ...listingStubs(listingPaths), ...inventory.record, ...packages.mirrorRecord };
    return {
        fs: confinedFileSystem(record, createVirtualFileSystem),
        nonMirrorVirtualPaths: inventory.nonMirrorVirtualPaths,
        packagesByName: packages.packagesByName,
        declaredDependencies: declaredDependenciesByDirectory(files, inventory.contentByPath),
        ...pathCanonicalizers(inventory.originalByLower, packages.mirrorToOriginal, packages.mirrorByLower),
    };
}
function declaredDependenciesByDirectory(files, contentByPath) {
    const byDirectory = new Map();
    for (const f of files) {
        if (basename(f.path) !== "package.json" || f.path.split("/").includes("node_modules"))
            continue;
        const parsed = tryParseJson(contentByPath.get(f.path) ?? "");
        if (isRecord(parsed))
            byDirectory.set(dirnameRepo(f.path), declaredDependencyNames(parsed));
    }
    return byDirectory;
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
function confinedFileSystem(record, createVirtualFileSystem) {
    const base = createVirtualFileSystem(record);
    return {
        ...base,
        readFile: (fileName) => {
            const result = base.readFile ? base.readFile(fileName) : undefined;
            // Explicit null (not undefined) on a miss — undefined falls through
            // to the real filesystem and breaks snapshot confinement.
            return result === undefined ? null : result;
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