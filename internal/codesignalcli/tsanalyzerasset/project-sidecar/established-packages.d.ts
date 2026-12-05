/** The package a bare specifier names: `left-pad/lib/x` is `left-pad`, `@acme/util/lib/x` is `@acme/util`. */
export declare function packageNameOf(specifier: string): string;
/** Every name a package.json declares in dependencies, devDependencies, peerDependencies or optionalDependencies. */
export declare function declaredDependencyNames(manifest: Record<string, unknown>): Set<string>;
/**
 * Whether a specifier that resolved to no file in the snapshot names a module the project establishes outside it: a runtime's
 * built-in, or a package that a package.json on the importing file's directory chain declares. A relative specifier that
 * resolved to no file establishes nothing.
 */
export declare function isEstablishedPackage(specifier: string, importerRepoPath: string, declaredByDirectory: ReadonlyMap<string, ReadonlySet<string>>): boolean;
//# sourceMappingURL=established-packages.d.ts.map