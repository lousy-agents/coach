import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
/** The operand behind parentheses, `as`, `satisfies`, `<T>` and `!`, which change the type a reader sees and not the value. */
export declare function withoutWrappers(expression: astns.Expression, compiler: AstCompiler): astns.Expression;
/** The array literal an expression is, or a const name was declared with. The checker types such a name as a union the native API
 * cannot take apart, so its declaration is the only place its elements can be read. */
export declare function arrayLiteralBehind(expression: astns.Expression, project: Project, compiler: AstCompiler): astns.ArrayLiteralExpression | undefined;
/** Whether a name was declared with a type written out, which says what it holds where its initializer does not. */
export declare function declaredWithType(expression: astns.Expression, project: Project, compiler: AstCompiler): boolean;
/** How deep the readers follow names, elements and union members before they stop reading and say the value is unread. */
export declare const HANDLER_DEPTH_BOUND = 16;
//# sourceMappingURL=reachability-callable-value.d.ts.map