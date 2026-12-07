import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import type { AstCompiler } from "./reachability-types.js";
import { type ResolvedHandler } from "./reachability-handler-binding.js";
import type { ProjectSnapshot } from "./vfs.js";
/**
 * Resolves a handler node to the function whose body is searched: an inline
 * arrow or function expression is the handler itself; an identifier resolves
 * through the checker -- following aliases, so an import or a re-export of a
 * first-party handler resolves too -- to a named function declaration that
 * holds a body (an overload set or an ambient declaration resolves to the one
 * with a body, and to nothing when none has one), or to a variable that holds
 * a function (boundHandler).
 */
export declare function resolveHandlerFunction(handler: astns.Node, project: Project, compiler: AstCompiler): ResolvedHandler | undefined;
/**
 * A handler with a name -- a function declaration, or the variable that holds
 * one -- is identified by it. An inline handler has none, so it is identified
 * by the registration it sits in -- method and route, plus its position among
 * inline handlers registered under the same label in the file, which keeps
 * them apart without tying the id to a line number. Both keep the
 * "file:<repo path>#<name>" shape the Go side parses.
 */
export declare function handlerSourceId(handler: ResolvedHandler, registration: astns.CallExpression, snapshot: ProjectSnapshot, acc: ReachabilityAccumulator, ast: typeof astns): string | undefined;
//# sourceMappingURL=reachability-handler.d.ts.map