import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { RegistrationShape } from "./reachability-registration.js";
import type { AstCompiler } from "./reachability-types.js";
import { type ProjectSnapshot } from "./vfs.js";
/** One thing a registration passes that might be a function the request reaches. */
export interface HandlerCandidate {
    node: astns.Node;
    /**
     * The candidate sits where a handler is expected, so a call or something unresolvable there is reported. A value in
     * an options object that is not named like a hook is only searched when it is a function, and skipped otherwise.
     */
    expected: boolean;
}
/**
 * Every argument that is not the path is a function the request may reach, middleware included, so each is a candidate; an
 * array literal of them is unpacked one level, and an options object contributes the values of its properties.
 */
export declare function handlerCandidates(call: astns.CallExpression, shape: RegistrationShape, ast: typeof astns): HandlerCandidate[];
/**
 * A call whose callee is imported from a package (`express.json()`, `cors()`), or bound by `require` of one, is
 * middleware this search has no business entering. A call to a function declared in the project is not. A package
 * is an import that does not resolve into the project, or that resolves into the node_modules mirror of a package
 * the snapshot carries.
 */
export declare function isCallToPackage(call: astns.CallExpression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): boolean;
//# sourceMappingURL=reachability-handler-arguments.d.ts.map