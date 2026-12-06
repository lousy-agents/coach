import { type ProjectSnapshot } from "./vfs.js";
/**
 * Resolves a relative specifier from a directory to the first-party JavaScript file it names on disk, as a bundler or Node
 * resolves a relative path: by extension and index probing alone, against the JavaScript the request names, and never under
 * node_modules. A TypeScript source the same specifier reaches wins, so ./foo.js that is foo.ts names no JavaScript, and a
 * declaration file beside the JavaScript does not hide it. The result is a repository path.
 */
export declare function relativeJavaScriptResolver(snapshot: ProjectSnapshot, javaScriptOnDisk: readonly string[]): (virtualDirectory: string, specifier: string) => string | undefined;
//# sourceMappingURL=javascript-on-disk-resolution.d.ts.map