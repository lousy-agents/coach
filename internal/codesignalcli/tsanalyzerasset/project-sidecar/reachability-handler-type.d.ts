import type * as astns from "typescript/unstable/ast";
import type { Project, Type } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
/**
 * Whether a type is one a framework runs: it has a call signature, or it is the global Function type, or it is an array or tuple
 * with an element of such a type (any element, for a tuple), or a union with such a member, or an object whose handler property
 * has such a type. `any`, `unknown` and an error type are not, and neither are primitives and objects without these. A type
 * nested past the depth bound is read as unread.
 *
 * A router is callable and registers routes (Express's Router, a Fastify instance), and is not a function the search could have
 * entered; where a caller says so, a callable type with a registration member is left out, and an array of such types with it.
 *
 * An array's element type is read through the number index, because an array-like value need not be a type reference, and the
 * checker's getTypeArguments panics on one that is not; it is asked only of an array or a tuple.
 */
export declare function isHandlerType(type: Type, project: Project, compiler: AstCompiler, skipRouters?: boolean, depth?: number): boolean;
/** Whether the value of an expression has a type a framework runs (see isHandlerType). */
export declare function hasHandlerType(expression: astns.Expression, project: Project, compiler: AstCompiler, skipRouters?: boolean): boolean;
/** Whether a value typed as an array or tuple holds elements of a type a framework runs. */
export declare function arrayLikeHoldsCallable(expression: astns.Expression, project: Project, compiler: AstCompiler, skipRouters?: boolean): boolean;
/** Whether an object-typed value has a handler property of a type a framework runs, as a spread of an options object does. */
export declare function holdsHandlerPropertyByType(expression: astns.Expression, project: Project, compiler: AstCompiler): boolean;
//# sourceMappingURL=reachability-handler-type.d.ts.map