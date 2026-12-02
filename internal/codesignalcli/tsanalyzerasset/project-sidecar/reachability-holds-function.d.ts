import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
/**
 * Whether a property of a route-options object holds a function, a list of them, or a value the compiler cannot type. A constant
 * or a nested literal is read through to what it holds, because without library types an array is no array type and every object
 * reads as array-like. A string, a number, a list of strings, or an object with no function in it holds none.
 */
export declare function holdsFunction(property: astns.ObjectLiteralElementLike, project: Project, compiler: AstCompiler): boolean;
//# sourceMappingURL=reachability-holds-function.d.ts.map