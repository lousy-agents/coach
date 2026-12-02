import type { Project, Type } from "typescript/unstable/sync";
import type * as astns from "typescript/unstable/ast";
import { type OptionAcceptor } from "./reachability-route-options.js";
import type { AstCompiler } from "./reachability-types.js";
/**
 * The type a call's resolved signature declares for the argument at index, or undefined when the compiler resolved no
 * signature (an unresolved receiver), where the argument's own shape is all there is to read. A rest parameter is read from its
 * written type, `Array<H>` or `H[]`, because the compiler hands back any for every argument that fills one.
 */
export declare function declaredParameterType(call: astns.CallExpression, index: number, project: Project, compiler: AstCompiler): Type | undefined;
/** Whether the argument at index fills the signature's rest parameter, where a spread or an argument typed any cannot be read. */
export declare function fillsRestParameter(call: astns.CallExpression, index: number, project: Project): boolean;
/**
 * Whether a value of this type can be called, directly or as a member of a union. An array of them is not read, because the
 * compiler API resolves no element type for an array reference; arrays are decided by the parameter that takes them.
 */
export declare function acceptsFunction(type: Type | undefined, project: Project, compiler: AstCompiler, depth?: number): boolean;
/** Whether a parameter of this type takes route options that carry the handler, as a Fastify `{ handler }` does. */
export declare function takesHandlerOption(declared: Type, project: Project, compiler: AstCompiler): boolean;
/**
 * The type the callee writes for the parameter at index, before the call's own arguments fill in its type parameters: the
 * resolved signature's instantiated type would read a hook off the argument itself, so `D extends object` would "declare" whatever
 * the argument names. A rest parameter and a signature with no declaration fall back to the instantiated type.
 */
export declare function writtenParameterType(call: astns.CallExpression, index: number, project: Project, compiler: AstCompiler): Type | undefined;
/** What the written options parameter positively declares. With no declared type, a named hook counts and a bare spread does not. */
export declare function optionAcceptor(declared: Type | undefined, project: Project, compiler: AstCompiler): OptionAcceptor;
//# sourceMappingURL=reachability-parameter-type.d.ts.map