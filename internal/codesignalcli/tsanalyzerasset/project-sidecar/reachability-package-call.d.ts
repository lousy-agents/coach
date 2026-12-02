import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
import { type ProjectSnapshot } from "./vfs.js";
/**
 * A call whose callee is imported from a package (`express.json()`, `cors()`), or bound by `require` of one, is
 * middleware this search has no business entering. A call to a function declared in the project is not. A package
 * is an import that does not resolve into the project, or that resolves into the node_modules mirror of a package
 * the snapshot carries.
 */
export declare function isCallToPackage(call: astns.CallExpression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): boolean;
//# sourceMappingURL=reachability-package-call.d.ts.map