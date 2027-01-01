/**
 * Every target of the package's "imports" field, at any depth of conditions and fallbacks, is a file under the package. An imports
 * target may name another package, which Node then looks for in node_modules, so one that does not start with "./" is refused.
 */
export declare function requirePackageImports(pkg: Record<string, unknown>): void;
//# sourceMappingURL=compiler-imports.d.ts.map