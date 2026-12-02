import type * as astns from "typescript/unstable/ast";
import type { Project, Type } from "typescript/unstable/sync";
import { type OptionAcceptor } from "./reachability-route-options.js";
import type { AstCompiler } from "./reachability-types.js";
/** The type node the callee writes for the parameter at index, or undefined for a rest parameter or a signature with no declaration. */
export declare function writtenParameterTypeNode(call: astns.CallExpression, index: number, project: Project): astns.TypeNode | undefined;
/**
 * The type the callee writes for the parameter at index, before the call's own arguments fill in its type parameters: the
 * resolved signature's instantiated type would read a hook off the argument itself, so `D extends object` would "declare" whatever
 * the argument names. A rest parameter and a signature with no declaration fall back to the instantiated type.
 */
export declare function writtenParameterType(call: astns.CallExpression, index: number, project: Project, compiler: AstCompiler): Type | undefined;
/**
 * What the written options parameter says about the hooks. `lists` is a hook the written type names itself, which the search
 * follows. `declares` is a hook it reaches through anything else (a generic, a mapped type, an intersection, an index signature
 * of handlers), which the search does not read and counts as a bound. With no declared type, a named hook is followed and a bare
 * spread is not.
 */
export declare function optionAcceptor(declared: Type | undefined, node: astns.TypeNode | undefined, project: Project, compiler: AstCompiler): OptionAcceptor;
//# sourceMappingURL=reachability-option-types.d.ts.map