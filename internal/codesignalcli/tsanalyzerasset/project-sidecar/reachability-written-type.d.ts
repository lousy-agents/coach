import type * as astns from "typescript/unstable/ast";
import type { Project, Type } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
/**
 * Whether the written type lists the property itself: an object type literal, or a plain interface, that names it. An alias, a
 * generic, an intersection, a union, a mapped type and an index signature list nothing, so the search does not read a hook
 * through them.
 */
export declare function writtenTypeLists(node: astns.TypeNode | undefined, name: string, project: Project, compiler: AstCompiler): boolean;
/** The type node the callee writes for the parameter at index, or undefined for a rest parameter or a signature with no declaration. */
export declare function writtenParameterTypeNode(call: astns.CallExpression, index: number, project: Project): astns.TypeNode | undefined;
/**
 * The type the callee writes for the parameter at index, before the call's own arguments fill in its type parameters: the
 * resolved signature's instantiated type would read a hook off the argument itself, so `D extends object` would "declare" whatever
 * the argument names. A rest parameter and a signature with no declaration fall back to the instantiated type.
 */
export declare function writtenParameterType(call: astns.CallExpression, index: number, project: Project, compiler: AstCompiler): Type | undefined;
//# sourceMappingURL=reachability-written-type.d.ts.map