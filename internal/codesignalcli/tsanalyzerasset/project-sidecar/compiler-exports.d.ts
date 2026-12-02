export declare function resolveExportURL(pkg: Record<string, unknown>, rootURL: URL, subpath: string): URL;
/**
 * Every module this loads is a file whose real path, after every link, is under the real directory of the compiler package, so
 * a link inside the package cannot make an export name a file somewhere else.
 */
export declare function requireInsidePackage(rootURL: URL, targets: readonly URL[]): Promise<void>;
/**
 * Every target of the package's "imports" field, at any depth of conditions and fallbacks, is a file under the package. An imports
 * target may name another package, which Node then looks for in node_modules, so one that does not start with "./" is refused.
 */
export declare function requirePackageImports(pkg: Record<string, unknown>): void;
//# sourceMappingURL=compiler-exports.d.ts.map