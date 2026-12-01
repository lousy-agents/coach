import { isWithinRoot, normalizeRoot } from "./discover.js";
import { isTypeScriptSourcePath } from "./source-extensions.js";
import { testHookDropRoot } from "./test-hook.js";
import { fromVirtualPath, toVirtualPath } from "./vfs.js";
export function computeRootScopes(roots, projects, snapshot, visited, files) {
    if (!roots || roots.length === 0)
        return undefined;
    const normalizedRoots = [...new Set(roots.map(normalizeRoot))].sort();
    const dropRoot = testHookDropRoot !== undefined ? normalizeRoot(testHookDropRoot) : undefined;
    const listed = listedByAnyProject(projects, snapshot);
    const unlisted = unlistedSources(listed, snapshot, files);
    const listedPaths = [...listed].map((path) => fromVirtualPath(path)).filter((path) => path !== undefined);
    return normalizedRoots
        .filter((root) => root !== dropRoot)
        .map((root) => rootScopeFor(root, projects, snapshot, visited, unlisted, listedPaths));
}
/** The files the opened projects list (rootFiles), wherever each project's tsconfig is, with how many projects list each. */
function listingCounts(projects, snapshot) {
    const counts = new Map();
    for (const project of projects) {
        const own = new Set([...project.rootFiles].map((virtualPath) => snapshot.canonicalizeVirtualPath(virtualPath)));
        for (const path of own)
            counts.set(path, (counts.get(path) ?? 0) + 1);
    }
    return counts;
}
function listedByAnyProject(projects, snapshot) {
    return new Set(listingCounts(projects, snapshot).keys());
}
/** How many files more than one opened project lists. Such a file is analysed once, by the first project in sorted order. */
export function countFilesListedByMultipleProjects(projects, snapshot) {
    return [...listingCounts(projects, snapshot).values()].filter((count) => count > 1).length;
}
/**
 * The TypeScript sources no opened project lists. A project lists the files its own include reaches (rootFiles), and a
 * file it only imports is analysed with it but not listed, so it is unlisted here. A source under a dot-prefixed
 * directory is left out, as the compiler's default include leaves it out.
 */
function unlistedSources(listed, snapshot, files) {
    return files
        .map((file) => file.path)
        .filter((path) => isDefaultIncluded(path) && !listed.has(snapshot.canonicalizeVirtualPath(toVirtualPath(path))))
        .sort();
}
function isDefaultIncluded(path) {
    return isTypeScriptSourcePath(path) && !path.split("/").some((segment) => segment.startsWith("."));
}
function rootScopeFor(root, projects, snapshot, visited, unlisted, listedPaths) {
    const candidates = new Set();
    for (const project of projects) {
        const configRepoPath = fromVirtualPath(project.configFileName);
        if (configRepoPath === undefined || !isWithinRoot(configRepoPath, root))
            continue;
        for (const virtualPath of project.rootFiles) {
            candidates.add(snapshot.canonicalizeVirtualPath(virtualPath));
        }
    }
    const analyzedPaths = [];
    const unanalyzedPaths = [];
    for (const candidate of candidates) {
        const repoPath = fromVirtualPath(candidate) ?? candidate;
        (visited.has(candidate) ? analyzedPaths : unanalyzedPaths).push(repoPath);
    }
    analyzedPaths.sort();
    unanalyzedPaths.sort();
    const unlistedPaths = unlisted.filter((path) => isWithinRoot(path, root));
    const listedFiles = listedPaths.filter((path) => isWithinRoot(path, root)).length;
    return {
        root,
        candidate_files: candidates.size,
        analyzed_files: analyzedPaths.length,
        analyzed_paths: analyzedPaths.length > 0 ? analyzedPaths : undefined,
        unanalyzed_paths: unanalyzedPaths.length > 0 ? unanalyzedPaths : undefined,
        unlisted_paths: unlistedPaths.length > 0 ? unlistedPaths : undefined,
        listed_files: listedFiles > 0 ? listedFiles : undefined,
    };
}
//# sourceMappingURL=analyze-roots.js.map