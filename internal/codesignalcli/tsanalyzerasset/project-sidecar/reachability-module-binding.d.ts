import type * as astns from "typescript/unstable/ast";
/** The module a binding takes its value from, and the name it asks of it: "default" for a default import, "*" for a namespace
 * import and "=" for a whole `require`d module. */
export interface ModuleBinding {
    readonly module: astns.StringLiteral;
    readonly exported: string;
    /** Whether the binding is a re-export, which hands on another module's export without using it. */
    readonly reexport: boolean;
}
/**
 * What a declaration binds from another module, or "local" for an `export { name }` of a binding in the same file, or undefined
 * when the declaration is not an import, a re-export or a `require` of a string literal. A type-only import binds no value, so
 * it is left out unless includeTypeOnly asks for every binding the file takes from a module.
 */
export declare function moduleBindingOf(declaration: astns.Node, ast: typeof astns, includeTypeOnly?: boolean): ModuleBinding | "local" | undefined;
//# sourceMappingURL=reachability-module-binding.d.ts.map