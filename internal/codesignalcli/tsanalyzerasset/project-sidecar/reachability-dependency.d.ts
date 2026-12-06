import { type ProjectSnapshot } from "./vfs.js";
/** A specifier names a package, and not a file, when it is neither relative nor absolute. */
export declare function isBareSpecifier(specifier: string): boolean;
/** The name a package.json lists a specifier under: `@scope/name` for `@scope/name/sub`, and `name` for `name/sub`. */
export declare function packageNameOf(specifier: string): string;
/**
 * Whether a bare specifier is positively a package: a Node built-in, or a package that a package.json governing the
 * importing file lists as a dependency, which is the nearest package.json above it and every one above that, up to the
 * snapshot root. A specifier that is neither could be first-party code behind a path alias that was not resolved, so it is
 * not assumed to be a package.
 */
export declare function isDependencySpecifier(specifier: string, fromVirtualPath: string, snapshot: ProjectSnapshot): boolean;
//# sourceMappingURL=reachability-dependency.d.ts.map