import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
/**
 * Whether call reads as an Express route registration from its syntax and its argument types alone: a route method or use, a
 * first argument that is a route path or a string the scan cannot read (see routePathKind), and a function passed after it.
 * An HTTP client's get with a config object, a cache or Redis get with a key and a callback, and use with no path are not
 * that shape. This is the one definition of the shape; a check that also asks the types about the receiver builds on it.
 */
export declare function looksLikeRouteRegistration(call: astns.CallExpression, project: Project, compiler: AstCompiler): boolean;
/** Whether the receiver's type has the method the call names, as an Express app, a router and an HTTP client all do. */
export declare function receiverHasMethod(callee: astns.PropertyAccessExpression, project: Project): boolean;
//# sourceMappingURL=reachability-route-shape.d.ts.map