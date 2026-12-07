import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { AstCompiler } from "./reachability-types.js";
import type { ProjectSnapshot } from "./vfs.js";
/** Whether a name or other value, once the syntactic forms are read, is a handler. A call that registers handlers reads it by
 * type; a use call reads a name that is a function with a body, which leaves a router held in a name out. */
export type HandlerLeaf = (expression: astns.Expression) => boolean;
/**
 * Whether an argument handed to a registration-shaped call is a handler the search left unread: a function written in place, a
 * call to anything that is not positively package code, an object literal whose handler property is one of those, an array
 * literal or spread holding one, a conditional with one in a branch, a name bound to such an array, or any other value the leaf
 * accepts, by default one whose type a framework runs (see isHandlerType). A name bound to an array literal is read through the
 * literal and then by its declared type, so `let chain: Handler[] = []` is a handler. Parentheses, `as`, `satisfies`, `<T>` and `!` are
 * looked through, so the operand is judged. A call whose arguments are none of these hands the framework nothing to run, which is
 * what an HTTP client's get and a cache's get with a key look like.
 *
 * A value typed any, or whose type the compiler could not resolve, is not counted on its own: an unresolved import is not read
 * here, so it is a known limit and not a guess. A name met again on the path being read contributes nothing, so a cycle ends,
 * and a value read past the depth bound, or one that throws, is read as unread.
 */
export declare function isHandlerLike(argument: astns.Expression, project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler, leaf?: HandlerLeaf): boolean;
/** What reading the arguments of a registration found: one of them is a handler the search left unread, or none is and one is
 * a value whose type reads as nothing only because the standard library is missing, so it could not be judged. */
export interface HandlerReading {
    readonly unread: boolean;
    readonly undecided: boolean;
}
export declare function readHandlers(handlers: readonly astns.Expression[], project: Project, snapshot: ProjectSnapshot, compiler: AstCompiler, leaf?: HandlerLeaf): HandlerReading;
//# sourceMappingURL=reachability-handler-like.d.ts.map