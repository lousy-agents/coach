import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
/**
 * Whether the argument at index, after the path, can hold a route handler: a handler itself, an array of them (Express
 * middleware, spread or not), or route options that carry a handler or a hook (a Fastify `{ handler }`, `{ preHandler }`). The
 * decision rests on the resolved signature, so a config object that merely has a function in it (an HTTP client's
 * `validateStatus`) is no registration. Where no signature resolved, an object with a function in it still counts.
 */
export declare function isHandlerArgument(call: astns.CallExpression, index: number, project: Project, compiler: AstCompiler): boolean;
/**
 * Whether a property of a route-options object holds a function, a list of them, or a value the compiler cannot type. A string or
 * an object in `handler` is no handler. Without library types every type reads as array-like, so only an object type can be a list.
 */
export declare function holdsFunction(property: astns.ObjectLiteralElementLike, project: Project, compiler: AstCompiler): boolean;
/** Whether the receiver's type has the method the call names, as an Express app, a router and an HTTP client all do. */
export declare function receiverHasMethod(callee: astns.PropertyAccessExpression, project: Project): boolean;
//# sourceMappingURL=reachability-handler-like.d.ts.map