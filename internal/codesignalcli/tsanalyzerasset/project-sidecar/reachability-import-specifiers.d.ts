import type * as astns from "typescript/unstable/ast";
/** The module a top-level statement brings in: an import, an import-equals require, a re-export (`export … from`), or a
 * variable initialised with a CommonJS require. A barrel that re-exports a framework imports it as surely as a file that
 * uses it directly. */
export declare function importedModuleSpecifier(statement: astns.Statement, ast: typeof astns): astns.StringLiteral | undefined;
//# sourceMappingURL=reachability-import-specifiers.d.ts.map