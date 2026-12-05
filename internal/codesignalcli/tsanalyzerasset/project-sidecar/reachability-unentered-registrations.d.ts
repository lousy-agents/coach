import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
import { type UnenteredRegistration } from "./reachability-use-call.js";
import type { ProjectSnapshot } from "./vfs.js";
/**
 * Whether the call is shaped like a route registration the search never enters, and whether it leaves a handler unread. Such a
 * call counts among the registrations an all-clear must cover, and raises the unresolved-handler gap only when one of the
 * arguments after its path is a handler (see isHandlerLike): a call that hands the framework nothing to run is counted and
 * raises no gap. The forms are a registration whose receiver the compiler cannot say has the method (an optional chain, a union
 * with undefined, a value typed any), a use call, an element-access call of a registration method, the first method call on a
 * route chain, a route call that takes an options object holding a handler, and a registration method whose path is a name or
 * an expression of a string type. Detection is unchanged and nothing is followed: this only says what was not read.
 */
export declare function classifyUnenteredRegistration(call: astns.CallExpression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): UnenteredRegistration | undefined;
//# sourceMappingURL=reachability-unentered-registrations.d.ts.map