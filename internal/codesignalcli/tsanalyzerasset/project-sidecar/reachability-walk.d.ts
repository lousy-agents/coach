import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";
export type HandlerFunction = astns.FunctionDeclaration | astns.ArrowFunction | astns.FunctionExpression | astns.MethodDeclaration;
export declare function walkSourceForReachability(fn: HandlerFunction, sourceId: string, acc: ReachabilityAccumulator, snapshot: ProjectSnapshot, project: Project, compiler: AstCompiler): void;
//# sourceMappingURL=reachability-walk.d.ts.map