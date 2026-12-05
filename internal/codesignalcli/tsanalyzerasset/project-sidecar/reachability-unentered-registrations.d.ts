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
 * Whether the call is shaped like a route registration the search never enters, and whether it leaves a handler unread. Such a
 * call counts among the registrations an all-clear must cover, and raises the unresolved-handler gap when it hands the
 * framework a function. The forms are a registration whose receiver the compiler cannot say has the method (an optional chain,
 * a union with undefined, a value typed any), a use call, an element-access call of a registration method, the first method call
 * on a route chain, a route call that takes an options object holding a handler, and a registration method whose path is an
 * expression of a string type. Detection is unchanged and nothing is followed: this only says what was not read.
 */
export declare function classifyUnenteredRegistration(call: astns.CallExpression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): UnenteredRegistration | undefined;
//# sourceMappingURL=reachability-unentered-registrations.d.ts.map