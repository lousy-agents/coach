import { isWithinRoot } from "./discover.js";

/** The analysed files whose relative imports reach each counted JavaScript file; a file reached only through the program has none. */
export function importersOf(
  importedJavaScript: readonly string[],
  relativeJavaScript: ReadonlyMap<string, readonly string[]>,
): ReadonlyMap<string, readonly string[]> {
  const importers = new Map<string, readonly string[]>();
  for (const path of importedJavaScript) {
    const reachedBy = relativeJavaScript.get(path);
    if (reachedBy !== undefined) importers.set(path, reachedBy);
  }
  return importers;
}

export function importersUnderRoot(importers: ReadonlyMap<string, readonly string[]>, root: string): Record<string, string[]> | undefined {
  const underThisRoot = [...importers].filter(([path]) => isWithinRoot(path, root));
  return underThisRoot.length > 0 ? Object.fromEntries(underThisRoot.map(([path, reachedBy]) => [path, [...reachedBy]])) : undefined;
}
