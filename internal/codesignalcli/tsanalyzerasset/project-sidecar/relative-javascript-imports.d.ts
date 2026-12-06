import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { ProjectSnapshot } from "./vfs.js";
/**
 * The first-party JavaScript files a relative import in an analysed file reaches, whatever the tsconfig says (#1180(b)),
 * each with the analysed files whose imports reach it.
 * The request names the JavaScript on disk under the roots, so a file outside them is never named. A type-only import is
 * not an import of the file, and a file the project reaches but does not list is not analysed, so its imports are not read.
 */
export declare function relativeJavaScriptImports(projects: readonly Project[], snapshot: ProjectSnapshot, visited: ReadonlySet<string>, javaScriptOnDisk: readonly string[], ast: typeof astns): Map<string, string[]>;
//# sourceMappingURL=relative-javascript-imports.d.ts.map