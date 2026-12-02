import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";
/**
 * The registry sink class a resolved call looks like a sink of, when the registry did not match its declaration: the call
 * names one of the class's sink methods, and the value it starts from has that class's type. A generated Prisma client
 * declares findMany on a delegate interface reached through a getter, which the registry's class-method match does not
 * see, so without this the call would be dropped with nothing said.
 */
export declare function unmatchedSinkClass(call: astns.CallExpression, project: Project, compiler: AstCompiler): string | undefined;
export declare function recordUnmatchedSinkCall(call: astns.CallExpression, className: string, sf: astns.SourceFile, snapshot: ProjectSnapshot, acc: ReachabilityAccumulator): void;
//# sourceMappingURL=reachability-unmatched-sink.d.ts.map