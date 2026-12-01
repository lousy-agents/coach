/** The extensions of TypeScript sources: .mts and .cts are the module-specific forms of .ts. */
const TYPESCRIPT_SOURCE_EXTENSION = /\.(ts|tsx|mts|cts)$/;
export function isTypeScriptSourcePath(path) {
    return TYPESCRIPT_SOURCE_EXTENSION.test(path);
}
/**
 * The source extension an import written with an emitted extension names: `.js` is `.ts`, `.jsx` is `.tsx`, `.mjs` is
 * `.mts` and `.cjs` is `.cts`. A path with any other extension is returned as it is.
 */
export function emittedToSourceExtension(path) {
    return path.replace(/\.jsx$/, ".tsx").replace(/\.js$/, ".ts").replace(/\.mjs$/, ".mts").replace(/\.cjs$/, ".cts");
}
//# sourceMappingURL=source-extensions.js.map