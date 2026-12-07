/** The analysed files whose relative imports reach each counted JavaScript file; a file reached only through the program has none. */
export declare function importersOf(importedJavaScript: readonly string[], relativeJavaScript: ReadonlyMap<string, readonly string[]>): ReadonlyMap<string, readonly string[]>;
export declare function importersUnderRoot(importers: ReadonlyMap<string, readonly string[]>, root: string): Record<string, string[]> | undefined;
//# sourceMappingURL=javascript-importers.d.ts.map