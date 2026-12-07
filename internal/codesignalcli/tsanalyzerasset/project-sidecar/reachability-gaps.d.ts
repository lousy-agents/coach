import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";
export type GapKind = "type_only" | "unresolved_external" | "dynamic_import";
export declare function gapDiagnosticInfo(gap: GapKind): {
    code: string;
    message: string;
};
export declare function classifyCalleeGap(call: astns.CallExpression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): GapKind | undefined;
/**
 * The import() call a dynamic-import gap on call belongs to: the one in the initializer of the variable the callee is reached
 * through, or, when that initializer holds none, the one behind the variable it reads (`const m = await lazy`), through any
 * number of such variables. A name destructured from a declaration is reached through that declaration. A gap at that
 * import() and one at a call through its result are then one gap, counted once.
 */
export declare function dynamicImportBehind(call: astns.CallExpression, project: Project, ast: typeof astns): astns.CallExpression | undefined;
export declare function leftmostIdentifier(expr: astns.Expression, ast: typeof astns): astns.Identifier | undefined;
export declare function enclosingImportDeclaration(node: astns.Node, ast: typeof astns): astns.ImportDeclaration | undefined;
//# sourceMappingURL=reachability-gaps.d.ts.map