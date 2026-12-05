import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";
/** A registration the search never enters: it counts among the registrations an all-clear must cover. */
export interface UnenteredRegistration {
    /** Whether a function the registration hands the framework is left unread, so that the search records the gap for it. */
    readonly handlersLeftUnread: boolean;
}
/**
 * A use call is a registration when it has a route path and a handler, as before, or when it hands the framework a function. It
 * leaves a handler unread when it is given a function, or a call whose callee is not positively package code: unknown is not
 * package, so a first-party factory is unread code. A router held in a name and an object are not functions the search could
 * have entered, and a call to a dependency or a Node built-in is middleware it has no business entering.
 */
export declare function classifyUseCall(call: astns.CallExpression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): UnenteredRegistration | undefined;
//# sourceMappingURL=reachability-use-call.d.ts.map