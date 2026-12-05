import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";
export declare function isRouteRegistrationCall(call: astns.CallExpression, project: Project, compiler: AstCompiler): boolean;
/**
 * Enters every argument after the path, and each element of an array literal of them: an inline function, or a name that
 * resolves to a function declaration or to a const or unwritten let holding a function, is searched (resolveHandlerFunction).
 * Anything else (an options or config object of any type, a call result, a member access) is one handler the search does not
 * enter, counted as not searched and never read as clean.
 */
export declare function processRouteRegistration(call: astns.CallExpression, sf: astns.SourceFile, project: Project, snapshot: ProjectSnapshot, acc: ReachabilityAccumulator, compiler: AstCompiler): void;
//# sourceMappingURL=reachability-routes.d.ts.map