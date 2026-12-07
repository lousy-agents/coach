import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";
/**
 * Records a call as a data-layer call, or names why it could not be told, when it is a registry method on a Prisma client
 * recognised by where it comes from (see sinkByOrigin). It says whether the call was one or the other; any other call is left to
 * the walk's other readings.
 */
export declare function recordSinkByOrigin(call: astns.CallExpression, sourceId: string, sf: astns.SourceFile, project: Project, snapshot: ProjectSnapshot, acc: ReachabilityAccumulator, compiler: AstCompiler): boolean;
//# sourceMappingURL=reachability-origin-sink.d.ts.map