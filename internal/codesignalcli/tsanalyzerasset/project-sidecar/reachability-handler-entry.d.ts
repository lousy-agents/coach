import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import { type ReachabilityAccumulator } from "./reachability-accumulator.js";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";
/**
 * Enters one handler node a registration hands the search: walks the function it names, or records why it could not. It says
 * the id of the source it entered, or undefined when it did not enter one. A registration recognised by the origin of its
 * receiver makes every fact from its handlers specifier-matched.
 */
export declare function enterHandler(handler: astns.Node, registration: astns.CallExpression, sf: astns.SourceFile, project: Project, snapshot: ProjectSnapshot, acc: ReachabilityAccumulator, compiler: AstCompiler, bySpecifier?: boolean): string | undefined;
//# sourceMappingURL=reachability-handler-entry.d.ts.map