import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
/** The operand behind parentheses, `as`, `satisfies`, `<T>` and `!`, which change the type a reader sees and not the value. */
export declare function withoutWrappers(expression: astns.Expression, compiler: AstCompiler): astns.Expression;
/** The array literal an expression is, or a const name was declared with. The checker types such a name as a union the native API
 * cannot take apart, so its declaration is the only place its elements can be read. */
export declare function arrayLiteralBehind(expression: astns.Expression, project: Project, compiler: AstCompiler): astns.ArrayLiteralExpression | undefined;
/** Whether a value typed as an array or tuple holds elements whose type is callable. The element type is read through the number
 * index, because an array-like value need not be a type reference, and the checker's getTypeArguments panics on one that is
 * not; it is asked only of an array or a tuple. */
export declare function arrayLikeHoldsCallable(expression: astns.Expression, project: Project, compiler: AstCompiler): boolean;
export declare function hasCallSignature(expression: astns.Expression, project: Project, compiler: AstCompiler): boolean;
//# sourceMappingURL=reachability-callable-value.d.ts.map