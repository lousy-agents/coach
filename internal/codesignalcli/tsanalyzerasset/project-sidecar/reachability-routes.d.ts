import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";
/** The method call shaped like a route registration: a registration method and a route path, then at least one more argument. */
export declare function routeShapedCallee(call: astns.CallExpression, ast: AstCompiler["ast"]): astns.PropertyAccessExpression | undefined;
export declare function receiverHasMethod(callee: astns.PropertyAccessExpression, project: Project): boolean;
/**
 * Whether the call is a registration the search enters: a registration method on a receiver that has it, or that comes from an
 * import of express whose types the snapshot does not hold (see expressReceiverOf), with a string or template
 * literal path, or, where the path is not written as a literal, a path the types show to be a route path (a const, a regular
 * expression, an array of them). A template that starts with a substitution is the exception: the scan cannot read where it points, so it
 * is left to the unread-path gap (see reachability-untraced-route.ts) instead of being entered as a route.
 */
export declare function isRouteRegistrationCall(call: astns.CallExpression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): boolean;
/** Whether the receiver's type has the method, which is what decides wherever the types resolve, or else it comes from express. */
export declare function receivesRegistrations(callee: astns.PropertyAccessExpression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): boolean;
/**
 * Enters every argument after the path, and each element of an array literal of them: an inline function, or a name that
 * resolves to a function declaration or to a const or unwritten let holding a function, is searched (resolveHandlerFunction).
 * Anything else (an options or config object of any type, a call result, a member access) is one handler the search does not
 * enter, counted as not searched and never read as clean. The registration counts as searched when it
 * entered every one of them and none of the walks met a gap.
 */
export declare function processRouteRegistration(call: astns.CallExpression, sf: astns.SourceFile, project: Project, snapshot: ProjectSnapshot, acc: ReachabilityAccumulator, compiler: AstCompiler): void;
//# sourceMappingURL=reachability-routes.d.ts.map