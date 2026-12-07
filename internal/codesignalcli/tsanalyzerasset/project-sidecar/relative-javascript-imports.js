import { relativeJavaScriptResolver } from "./javascript-on-disk-resolution.js";
import { relativeSpecifiers } from "./relative-specifiers.js";
/**
 * The first-party JavaScript files a relative import in an analysed file reaches, whatever the tsconfig says (#1180(b)),
 * each with the analysed files whose imports reach it.
 * The request names the JavaScript on disk under the roots, so a file outside them is never named. A type-only import is
 * not an import of the file, and a file the project reaches but does not list is not analysed, so its imports are not read.
 */
export function relativeJavaScriptImports(projects, snapshot, visited, javaScriptOnDisk, ast) {
    const reached = new Map();
    if (javaScriptOnDisk.length === 0)
        return new Map();
    const resolve = relativeJavaScriptResolver(snapshot, javaScriptOnDisk);
    for (const { sourceFile, virtualPath } of analysedSourceFiles(projects, snapshot, visited)) {
        const directory = virtualPath.slice(0, virtualPath.lastIndexOf("/"));
        for (const specifier of relativeSpecifiers(sourceFile, ast)) {
            const repoPath = resolve(directory, specifier);
            if (repoPath === undefined)
                continue;
            const importers = reached.get(repoPath) ?? new Set();
            importers.add(snapshot.toRepoPath(virtualPath) ?? virtualPath);
            reached.set(repoPath, importers);
        }
    }
    return new Map([...reached].map(([javaScript, importers]) => [javaScript, [...importers].sort()]));
}
function* analysedSourceFiles(projects, snapshot, visited) {
    const done = new Set();
    for (const project of projects) {
        for (const rootFile of project.rootFiles) {
            const canonical = snapshot.canonicalizeVirtualPath(rootFile);
            if (!visited.has(canonical) || done.has(canonical))
                continue;
            const sourceFile = project.program.getSourceFile(rootFile) ?? project.program.getSourceFile(canonical);
            if (sourceFile === undefined)
                continue;
            done.add(canonical);
            yield { sourceFile, virtualPath: canonical };
        }
    }
}
//# sourceMappingURL=relative-javascript-imports.js.map