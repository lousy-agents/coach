import type { Project, Type } from "typescript/unstable/sync";
import type * as astns from "typescript/unstable/ast";
import type { AstCompiler } from "./reachability-types.js";
/**
 * The type a call's resolved signature declares for the argument at index, or undefined when the compiler resolved no
 * signature (an unresolved receiver), where the argument's own shape is all there is to read.
 */
export declare function declaredParameterType(call: astns.CallExpression, index: number, project: Project): Type | undefined;
/**
 * Whether a value of this type can be called, directly or as a member of a union. An array of them is not read, because the
 * compiler API resolves no element type for an array reference; arrays are decided by the parameter that takes them.
 */
export declare function acceptsFunction(type: Type | undefined, project: Project, compiler: AstCompiler, depth?: number): boolean;
/** Whether a parameter of this type takes route options that carry the handler, as a Fastify `{ handler }` does. */
export declare function takesHandlerOption(declared: Type, project: Project, compiler: AstCompiler): boolean;
//# sourceMappingURL=reachability-parameter-type.d.ts.map