import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";
/**
 * Whether an argument handed to a registration-shaped call is a handler the search left unread: a function written in place, an
 * expression whose type has a call signature, a call to anything that is not positively package code, an object literal whose
 * handler property is one of those, or an array literal or spread holding one. Parentheses, `as`, `satisfies`, `<T>` and `!` are
 * looked through, so the operand is judged. A call whose arguments are none of these hands the framework nothing to run, which is what
 * an HTTP client's get and a cache's get with a key look like.
 *
 * A value typed any, or whose type the compiler could not resolve, is not counted on its own: an unresolved import is not read
 * here, so it is a known limit and not a guess.
 */
export declare function isHandlerLike(argument: astns.Expression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler): boolean;
//# sourceMappingURL=reachability-handler-like.d.ts.map