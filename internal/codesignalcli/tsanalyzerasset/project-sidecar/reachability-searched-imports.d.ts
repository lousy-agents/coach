import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import type { AstCompiler } from "./reachability-types.js";
import { type ProjectSnapshot } from "./vfs.js";
export declare const DYNAMIC_IMPORT_IN_SEARCHED_CODE = "a dynamic import() in the code searched for a route handler loads a module the search does not follow, so that handler's search is incomplete";
/**
 * Records the dynamic-import gap at every import() in the first-party code searched for a handler: the file that registers it,
 * the file that declares it, and every first-party module those import statically, transitively. Where the imported value goes
 * is not tracked, so an import() whose result reaches the handler through any holder, cast or member is counted. It says whether
 * that code holds any import(), so each handler that reaches one is known not to be clean, however many handlers share it.
 */
export declare function recordDynamicImportsInSearchedCode(files: readonly astns.SourceFile[], project: Project, snapshot: ProjectSnapshot, acc: ReachabilityAccumulator, compiler: AstCompiler): boolean;
//# sourceMappingURL=reachability-searched-imports.d.ts.map