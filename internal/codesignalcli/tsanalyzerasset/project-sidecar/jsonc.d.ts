/**
 * Reads the JSON-with-comments a tsconfig file is: comments and trailing commas are allowed and a byte-order mark is
 * ignored. It returns undefined for text that is not an object, because the compiler reports a malformed config itself
 * when it opens the project; this reader only needs `references`.
 */
export declare function parseJsonc(text: string): Record<string, unknown> | undefined;
//# sourceMappingURL=jsonc.d.ts.map