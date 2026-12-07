import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";
/**
 * A call whose callee is imported from a package is middleware this search has no business entering, and a call to a
 * function declared in the project is not. A call is to a package only when its specifier is positively one: a Node
 * built-in, or a dependency that a package.json governing the file lists. An import that is neither is first-party code
 * whose location was not resolved (a path alias with no `paths`, say), and a dependency that resolves to first-party source
 * is that source, so both are handled as a relative import is.
 */
export declare function isCallToPackage(call: astns.CallExpression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): boolean;
//# sourceMappingURL=reachability-package-call.d.ts.map