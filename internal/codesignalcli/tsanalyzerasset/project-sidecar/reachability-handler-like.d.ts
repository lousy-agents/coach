import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
/**
 * Whether the argument at index, after the path, can hold a route handler: a handler itself, an array of them (Express
 * middleware, spread or not), or route options that write a handler, a hook, or anything the search cannot take apart. An
 * object is decided by what it writes, never by the parameter type that takes it.
 */
export declare function isHandlerArgument(call: astns.CallExpression, index: number, project: Project, compiler: AstCompiler): boolean;
/** Whether the receiver's type has the method the call names, as an Express app, a router and an HTTP client all do. */
export declare function receiverHasMethod(callee: astns.PropertyAccessExpression, project: Project): boolean;
//# sourceMappingURL=reachability-handler-like.d.ts.map