import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import type { AstCompiler } from "./reachability-types.js";
import { type ProjectSnapshot } from "./vfs.js";
/**
 * The registry sink class a resolved call looks like a sink of, when the registry did not match its declaration: the call
 * names one of the class's sink methods, and either the value it starts from has that class's type, or the method is declared
 * beside the class (a generated Prisma client's delegate, reached through a getter or destructured from the client), or in
 * the class's package (an $extends client's model, declared in the package's runtime library). The registry's class-method
 * match sees none of these, so without this the call would be dropped with nothing said.
 */
export declare function unmatchedSinkClass(call: astns.CallExpression, declNode: astns.Node, project: Project, compiler: AstCompiler): string | undefined;
export declare function recordUnmatchedSinkCall(call: astns.CallExpression, className: string, sf: astns.SourceFile, snapshot: ProjectSnapshot, acc: ReachabilityAccumulator): void;
//# sourceMappingURL=reachability-unmatched-sink.d.ts.map