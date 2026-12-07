import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import { type ReachabilityAccumulator } from "./reachability-accumulator.js";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";
/**
 * Enters one handler node a registration hands the search: walks the function it names, or records why it could not. It says
 * the id of the source it entered, or undefined when it did not enter one.
 */
export declare function enterHandler(handler: astns.Node, registration: astns.CallExpression, sf: astns.SourceFile, project: Project, snapshot: ProjectSnapshot, acc: ReachabilityAccumulator, compiler: AstCompiler): string | undefined;
//# sourceMappingURL=reachability-handler-entry.d.ts.map