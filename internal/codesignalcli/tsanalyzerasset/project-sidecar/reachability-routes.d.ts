import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";
export declare function isRouteRegistrationCall(call: astns.CallExpression, project: Project, compiler: AstCompiler): boolean;
/**
 * A call shaped like a route registration whose receiver the compiler cannot say has the method, such as an optional
 * chain or a union with undefined. The search never enters it, so it counts among the registrations an all-clear must cover
 * and raises no gap of its own.
 */
export declare function isUnrecognisedRouteRegistrationCall(call: astns.CallExpression, project: Project, compiler: AstCompiler): boolean;
export declare function processRouteRegistration(call: astns.CallExpression, sf: astns.SourceFile, project: Project, snapshot: ProjectSnapshot, acc: ReachabilityAccumulator, compiler: AstCompiler): void;
//# sourceMappingURL=reachability-routes.d.ts.map