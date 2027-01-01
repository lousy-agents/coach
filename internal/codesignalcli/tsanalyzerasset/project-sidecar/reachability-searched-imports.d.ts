import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";
export declare const DYNAMIC_IMPORT_IN_SEARCHED_CODE = "a dynamic import() in the code searched for a route handler loads a module the search does not follow, so that handler's search is incomplete";
export declare const unestablishedImportMessage: (specifier: string, file: string) => string;
/** Which of the two gaps a search records. A handler the walk never entered has no body whose import() calls matter, but the
 * file that registers it is still code the search covers. */
interface SearchedGapKinds {
    dynamicImports: boolean;
}
export declare const UNESTABLISHED_ONLY: SearchedGapKinds;
/**
 * Records a gap at every import in the first-party code searched for a handler that the search does not follow: the file that
 * registers it, the file that declares it, and every first-party module those import statically, transitively. An import() is
 * the dynamic-import gap, where the imported value goes is not tracked, so one whose result reaches the handler through any
 * holder, cast or member is counted. A static value import that resolves to no file in the snapshot, and is neither a built-in
 * module nor a package a package.json on the importing file's directory chain declares, is the unestablished-import gap. It says
 * whether that code holds any such import, so each handler that reaches one is known not to be clean, however many share it.
 */
export declare function recordUnfollowedImportsInSearchedCode(files: readonly astns.SourceFile[], project: Project, snapshot: ProjectSnapshot, acc: ReachabilityAccumulator, compiler: AstCompiler, kinds?: SearchedGapKinds): boolean;
export {};
//# sourceMappingURL=reachability-searched-imports.d.ts.map