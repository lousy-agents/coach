import type * as astns from "typescript/unstable/ast";
import type { AstCompiler } from "./reachability-types.js";
export declare function isLiteralProperty(property: astns.ObjectLiteralElementLike, compiler: AstCompiler): boolean;
/** Whether an expression is written as data only: a string, a number, a boolean or null, and a list or an object of them. */
export declare function isLiteralData(value: astns.Expression, compiler: AstCompiler): boolean;
//# sourceMappingURL=reachability-literal-data.d.ts.map