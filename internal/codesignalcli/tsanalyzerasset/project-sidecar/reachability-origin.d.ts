import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";
/** How many first-party re-exports, and aliases of a binding, the search follows to where a binding comes from. A chain past
 * it is a gap, because the binding may still come from a framework. */
export declare const ORIGIN_HOP_CAP = 8;
/**
 * Where the value of a binding comes from, read without its framework's types:
 * - package: an import of, or a `require` of, a package the project declares, that the snapshot does not resolve, naming what
 *   it takes from it;
 * - value: an expression a first-party variable or default export holds;
 * - hop_cap: the chain of re-exports and aliases is longer than ORIGIN_HOP_CAP;
 * - untraced: anything else.
 */
export type BindingOrigin = {
    readonly kind: "package";
    readonly specifier: string;
    readonly exported: string;
} | {
    readonly kind: "value";
    readonly expression: astns.Expression;
} | {
    readonly kind: "hop_cap";
} | {
    readonly kind: "untraced";
};
/** What the walk reads and writes: the checker's project, the snapshot that says what a package.json declares, and the compiler. */
export interface OriginContext {
    readonly project: Project;
    readonly snapshot: ProjectSnapshot;
    readonly compiler: AstCompiler;
}
/**
 * Follows a name through imports, re-exports and aliases (`const server = app`) to where its value comes from. A package that
 * the snapshot resolves is never an origin: its types decide, so a workspace package or a `paths` alias named like a framework
 * is first-party code and reads as untraced. An unresolved bare specifier is a package only where a package.json declares it.
 */
export declare function originOfName(name: astns.Identifier, context: OriginContext): BindingOrigin;
//# sourceMappingURL=reachability-origin.d.ts.map