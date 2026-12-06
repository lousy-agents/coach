import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";
/** A registration the search never enters: it counts among the registrations an all-clear must cover. */
export interface UnenteredRegistration {
    /** Whether a function the registration hands the framework is left unread, so that the search records the gap for it. */
    readonly handlersLeftUnread: boolean;
    /** Whether no handler was found but one argument could not be judged for want of the standard library (see readHandlers). */
    readonly handlersUndecided: boolean;
}
/**
 * A use call is a registration when it has a route path and a handler, as before, or when it hands the framework a function. It
 * leaves a handler unread by the same definition as any registration (see isHandlerLike), with one difference in what a name is:
 * here a name is a handler when it resolves to a function with a body in the code under analysis, not when its type is callable,
 * because Express's router type is callable and a router held in a name is not a function the search could have entered. A call
 * whose callee is not positively package code is unread, so a first-party factory is; a call to a dependency or a Node built-in
 * is middleware it has no business entering.
 */
export declare function classifyUseCall(call: astns.CallExpression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): UnenteredRegistration | undefined;
//# sourceMappingURL=reachability-use-call.d.ts.map