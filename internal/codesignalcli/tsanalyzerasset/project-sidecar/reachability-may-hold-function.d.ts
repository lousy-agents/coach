import type { Project, Type } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
/**
 * Whether a value of this type can hold a function the search never sees. Only a closed object whose every member, down to
 * MAX_TYPE_DEPTH, is plain data is read as clean: a callable, an any or unknown member, an index signature, or a type nested
 * deeper than the search reads is not. A type that contains itself is read once, so a recursive record of data is clean.
 */
export declare function mayHoldFunction(type: Type | undefined, project: Project, compiler: AstCompiler, path?: ReadonlySet<number>): boolean;
//# sourceMappingURL=reachability-may-hold-function.d.ts.map