import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";
/** The method call shaped like a route registration: a registration method and a route path, then at least one more argument. */
export declare function routeShapedCallee(call: astns.CallExpression, ast: AstCompiler["ast"]): astns.PropertyAccessExpression | undefined;
export declare function receiverHasMethod(callee: astns.PropertyAccessExpression, project: Project): boolean;
export declare function isRouteRegistrationCall(call: astns.CallExpression, project: Project, compiler: AstCompiler): boolean;
/**
 * Enters every argument after the path: a name that resolves to a function declaration, or each element of an array literal of
 * them, is searched. Anything else (an inline function, an options or config object of any type, a call result) is one handler
 * the search does not enter, counted as not searched and never read as clean. The registration counts as searched when it
 * entered every one of them and none of the walks met a gap.
 */
export declare function processRouteRegistration(call: astns.CallExpression, sf: astns.SourceFile, project: Project, snapshot: ProjectSnapshot, acc: ReachabilityAccumulator, compiler: AstCompiler): void;
//# sourceMappingURL=reachability-routes.d.ts.map