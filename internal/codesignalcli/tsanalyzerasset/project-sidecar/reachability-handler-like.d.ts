import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
/**
 * Whether the second argument can be a route handler: a function (an inline one, a named one, or the result of a call such as
 * middleware), a value the compiler cannot type, or an expression that resolves through a dynamic import. An object or a
 * literal is not, so a client call such as http.post("/x", { a: 1 }) is no route registration.
 */
export declare function isHandlerLike(handlerArg: astns.Expression, project: Project, compiler: AstCompiler): boolean;
/** Whether the receiver's type has the method the call names, as an Express app, a router and an HTTP client all do. */
export declare function receiverHasMethod(callee: astns.PropertyAccessExpression, project: Project): boolean;
//# sourceMappingURL=reachability-handler-like.d.ts.map