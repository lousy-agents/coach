export declare function resolveExportURL(pkg: Record<string, unknown>, rootURL: URL, subpath: string): URL;
/**
 * Node's rule for the target of an exports entry: it starts with "./" and no segment after that is empty, ".", ".." or
 * "node_modules", so it can only name a file under the package. Anything else is read as a path out of it.
 */
export declare function isPackageTarget(target: string): boolean;
/**
 * Every module this loads is a file whose real path, after every link, is under the real directory of the compiler package, so
 * a link inside the package cannot make an export name a file somewhere else.
 */
export declare function requireInsidePackage(rootURL: URL, targets: readonly URL[]): Promise<void>;
//# sourceMappingURL=compiler-exports.d.ts.map