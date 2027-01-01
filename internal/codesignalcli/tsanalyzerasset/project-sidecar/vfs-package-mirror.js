import { basename, dirnameRepo, toVirtualPath, VIRTUAL_ROOT } from "./vfs-paths.js";
export function mirrorInSnapshotPackages(files, contentByPath) {
    const packagesByName = new Map();
    const mirrorRecord = {};
    const mirrorToOriginal = new Map();
    const mirrorByLower = new Map();
    for (const f of files) {
        if (basename(f.path) !== "package.json")
            continue;
        const parsed = tryParseJson(contentByPath.get(f.path) ?? "");
        if (!isRecord(parsed) || typeof parsed.name !== "string" || parsed.name === "")
            continue;
        const name = parsed.name;
        const dirRepo = dirnameRepo(f.path);
        packagesByName.set(name, {
            name,
            dirVirtual: toVirtualPath(dirRepo),
            exports: parsed.exports,
            main: typeof parsed.main === "string" ? parsed.main : undefined,
        });
        const tree = packageMirrorEntries(name, dirRepo, files, contentByPath);
        Object.assign(mirrorRecord, tree.record);
        for (const [k, v] of tree.mirrorToOriginal)
            mirrorToOriginal.set(k, v);
        for (const [k, v] of tree.mirrorByLower)
            mirrorByLower.set(k, v);
    }
    return { packagesByName, mirrorRecord, mirrorToOriginal, mirrorByLower };
}
function packageMirrorEntries(name, dirRepo, files, contentByPath) {
    const record = {};
    const mirrorToOriginal = new Map();
    const mirrorByLower = new Map();
    const mirrorDir = `${VIRTUAL_ROOT}/node_modules/${name}`;
    const prefix = dirRepo === "" ? "" : `${dirRepo}/`;
    for (const other of files) {
        if (!fileBelongsToPackage(other.path, dirRepo, prefix))
            continue;
        const suffix = other.path.slice(prefix.length);
        const mirrorPath = suffix === "" ? mirrorDir : `${mirrorDir}/${suffix}`;
        const originalVirtual = toVirtualPath(other.path);
        record[mirrorPath] = contentByPath.get(other.path) ?? "";
        mirrorToOriginal.set(mirrorPath, originalVirtual);
        mirrorByLower.set(mirrorPath.toLowerCase(), originalVirtual);
    }
    return { record, mirrorToOriginal, mirrorByLower };
}
function fileBelongsToPackage(path, dirRepo, prefix) {
    if (dirRepo !== "" && !path.startsWith(prefix))
        return false;
    if (dirRepo === "" && path.startsWith("node_modules/"))
        return false;
    return true;
}
export function tryParseJson(text) {
    try {
        return JSON.parse(text);
    }
    catch {
        return undefined;
    }
}
export function isRecord(v) {
    return typeof v === "object" && v !== null && !Array.isArray(v);
}
//# sourceMappingURL=vfs-package-mirror.js.map