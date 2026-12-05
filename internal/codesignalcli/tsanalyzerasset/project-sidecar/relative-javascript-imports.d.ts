import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import { type ProjectSnapshot } from "./vfs.js";
/**
 * The first-party JavaScript files a relative import in an analysed file reaches, whatever the tsconfig says (#1180(b)).
 * A relative path is resolved as a bundler or Node resolves it, by extension and index probing alone, against the
 * JavaScript the request names as being on disk under the roots: no baseUrl, no paths, no package exports, and nothing
 * under node_modules. A TypeScript source the same specifier reaches wins, so ./foo.js that is foo.ts is not JavaScript,
 * and a declaration file beside the JavaScript does not hide it. A type-only import is not an import of the file.
 */
export declare function relativeJavaScriptImports(projects: readonly Project[], snapshot: ProjectSnapshot, visited: ReadonlySet<string>, javaScriptOnDisk: readonly string[], ast: typeof astns): string[];
//# sourceMappingURL=relative-javascript-imports.d.ts.map