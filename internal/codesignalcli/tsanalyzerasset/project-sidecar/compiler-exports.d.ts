export declare function resolveExportURL(pkg: Record<string, unknown>, rootURL: URL, subpath: string): URL;
/**
 * Every module this loads is a file whose real path, after every link, is under the real directory of the compiler package, so
 * a link inside the package cannot make an export name a file somewhere else.
 */
export declare function requireInsidePackage(rootURL: URL, targets: readonly URL[]): Promise<void>;
//# sourceMappingURL=compiler-exports.d.ts.map