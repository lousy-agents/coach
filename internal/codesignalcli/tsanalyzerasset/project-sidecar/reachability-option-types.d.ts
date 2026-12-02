import type * as astns from "typescript/unstable/ast";
import type { Project, Type } from "typescript/unstable/sync";
import { type OptionAcceptor } from "./reachability-route-options.js";
import type { AstCompiler } from "./reachability-types.js";
/**
 * The type the callee writes for the parameter at index, before the call's own arguments fill in its type parameters: the
 * resolved signature's instantiated type would read a hook off the argument itself, so `D extends object` would "declare" whatever
 * the argument names. A rest parameter and a signature with no declaration fall back to the instantiated type.
 */
export declare function writtenParameterType(call: astns.CallExpression, index: number, project: Project, compiler: AstCompiler): Type | undefined;
/** What the written options parameter positively declares. With no declared type, a named hook counts and a bare spread does not. */
export declare function optionAcceptor(declared: Type | undefined, project: Project, compiler: AstCompiler): OptionAcceptor;
//# sourceMappingURL=reachability-option-types.d.ts.map