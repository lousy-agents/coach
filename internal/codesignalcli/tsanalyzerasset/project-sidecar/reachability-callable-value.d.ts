import type * as astns from "typescript/unstable/ast";
import type { Project, Type } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
/** The operand behind parentheses, `as`, `satisfies`, `<T>` and `!`, which change the type a reader sees and not the value. */
export declare function withoutWrappers(expression: astns.Expression, compiler: AstCompiler): astns.Expression;
/** The array literal an expression is, or a const name was declared with. The checker types such a name as a union the native API
 * cannot take apart, so its declaration is the only place its elements can be read. */
export declare function arrayLiteralBehind(expression: astns.Expression, project: Project, compiler: AstCompiler): astns.ArrayLiteralExpression | undefined;
/** How deep the readers follow names, elements and union members before they stop reading and say the value is unread. */
export declare const HANDLER_DEPTH_BOUND = 16;
/**
 * Whether a type is one a framework runs: it has a call signature, or it is an array or tuple with an element of such a type
 * (any element, for a tuple), or a union with such a member. `any`, `unknown` and an error type are not, and neither are
 * primitives and objects without a call signature. A type nested past the depth bound is read as unread.
 *
 * An array's element type is read through the number index, because an array-like value need not be a type reference, and the
 * checker's getTypeArguments panics on one that is not; it is asked only of an array or a tuple.
 */
export declare function isHandlerType(type: Type, project: Project, compiler: AstCompiler, depth?: number): boolean;
/** Whether the value of an expression has a type a framework runs (see isHandlerType). */
export declare function hasHandlerType(expression: astns.Expression, project: Project, compiler: AstCompiler): boolean;
/** Whether a value typed as an array or tuple holds elements of a type a framework runs. */
export declare function arrayLikeHoldsCallable(expression: astns.Expression, project: Project, compiler: AstCompiler): boolean;
//# sourceMappingURL=reachability-callable-value.d.ts.map