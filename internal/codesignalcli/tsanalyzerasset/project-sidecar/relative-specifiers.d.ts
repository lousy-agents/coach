import type * as astns from "typescript/unstable/ast";
/** The relative module specifiers a source file loads as values: an import, a re-export, an import-equals require, a require call or a dynamic import. A type-only import loads nothing. */
export declare function relativeSpecifiers(sourceFile: astns.SourceFile, ast: typeof astns): string[];
//# sourceMappingURL=relative-specifiers.d.ts.map