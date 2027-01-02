import type { BaseUrl } from "./base-url.js";
import { type Diagnostic, type ImportEdgeFact } from "./protocol.js";
import { type ProjectSnapshot } from "./vfs.js";
export interface JudgedEdges {
    edges: ImportEdgeFact[];
    diagnostics: Diagnostic[];
}
/**
 * Settles the bare specifiers of a `baseUrl` project's edges that resolved to no file. A declared dependency is a
 * package, as TypeScript 5 reads it after `baseUrl`. A specifier whose first segment names something under `baseUrl`,
 * or one an alias claimed, is first-party code Coach could not follow, and is reported with one cause per config.
 */
export declare function judgeBaseUrlEdges(edges: readonly ImportEdgeFact[], declared: BaseUrl, snapshot: ProjectSnapshot, repositoryPaths: readonly string[]): JudgedEdges;
//# sourceMappingURL=base-url-edges.d.ts.map