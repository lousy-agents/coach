import { isWithinRoot } from "./discover.js";
/** The analysed files whose relative imports reach each counted JavaScript file; a file reached only through the program has none. */
export function importersOf(importedJavaScript, relativeJavaScript) {
    const importers = new Map();
    for (const path of importedJavaScript) {
        const reachedBy = relativeJavaScript.get(path);
        if (reachedBy !== undefined)
            importers.set(path, reachedBy);
    }
    return importers;
}
export function importersUnderRoot(importers, root) {
    const underThisRoot = [...importers].filter(([path]) => isWithinRoot(path, root));
    return underThisRoot.length > 0 ? Object.fromEntries(underThisRoot.map(([path, reachedBy]) => [path, [...reachedBy]])) : undefined;
}
//# sourceMappingURL=javascript-importers.js.map