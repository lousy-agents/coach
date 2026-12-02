import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
/**
 * Whether a property of a route-options object holds a function, a list of them, or a value the compiler cannot type. A string or
 * an object in `handler` is no handler. Without library types every type reads as array-like, so only an object type can be a list.
 */
export declare function holdsFunction(property: astns.ObjectLiteralElementLike, project: Project, compiler: AstCompiler): boolean;
//# sourceMappingURL=reachability-holds-function.d.ts.map