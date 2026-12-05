import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import type { AstCompiler } from "./reachability-types.js";
import { type ProjectSnapshot } from "./vfs.js";
/**
 * Records the dynamic-import gap at every import() in the first-party code searched for a handler: the file that registers it
 * and every first-party module it imports statically, transitively, which includes the file that declares the handler. Where
 * the imported value goes is not tracked, so an import() whose result reaches the handler through any holder, cast or member
 * is counted.
 */
export declare function recordDynamicImportsInSearchedCode(registrationFile: astns.SourceFile, project: Project, snapshot: ProjectSnapshot, acc: ReachabilityAccumulator, compiler: AstCompiler): void;
//# sourceMappingURL=reachability-searched-imports.d.ts.map