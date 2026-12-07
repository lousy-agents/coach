import type * as astns from "typescript/unstable/ast";
/** Whether the statement holding specifier may bind one of names: an import or re-export that names one, or whose bindings
 * cannot be read from its syntax (a default or namespace import, export *, a require). */
export declare function mayBindRequiredExport(specifier: astns.StringLiteral, names: readonly string[], ast: typeof astns): boolean;
//# sourceMappingURL=reachability-required-export-bindings.d.ts.map