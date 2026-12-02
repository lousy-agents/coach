import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { OptionAcceptor } from "./reachability-route-options.js";
import type { AstCompiler } from "./reachability-types.js";
/**
 * Whether the written type lists the property itself: an object type literal, or a plain interface, that names it. An alias, a
 * generic, an intersection, a union, a mapped type and an index signature list nothing, so the search does not read a hook
 * through them.
 */
export declare function writtenTypeLists(node: astns.TypeNode | undefined, name: string, project: Project, compiler: AstCompiler): boolean;
/** The type node the callee writes for the parameter at index, or undefined for a rest parameter or a signature with no declaration. */
export declare function writtenParameterTypeNode(call: astns.CallExpression, index: number, project: Project): astns.TypeNode | undefined;
/** The hooks the callee's written options parameter lists itself. */
export declare function optionAcceptor(node: astns.TypeNode | undefined, project: Project, compiler: AstCompiler): OptionAcceptor;
//# sourceMappingURL=reachability-written-type.d.ts.map