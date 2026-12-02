import type * as astns from "typescript/unstable/ast";
import type { Project } from "typescript/unstable/sync";
import type { ReachabilityAccumulator } from "./reachability-accumulator.js";
import type { AstCompiler } from "./reachability-types.js";
import type { RegistrationShape } from "./reachability-registration.js";
import type { HandlerFunction } from "./reachability-walk.js";
import type { ProjectSnapshot } from "./vfs.js";
/**
 * Resolves handlerArg to the function whose body is searched: an inline
 * arrow or function expression, or a method written in an options object, is the handler itself; an identifier
 * resolves to the FunctionDeclaration it names, following one alias hop via
 * Checker.getAliasedSymbol when the identifier's symbol itself is an alias
 * (e.g. `import { h } from "./handlers"` -- the identifier's own
 * declaration is the ImportSpecifier, not the function).
 */
export declare function resolveHandlerFunction(handlerArg: astns.Node, project: Project, compiler: AstCompiler): HandlerFunction | undefined;
/**
 * A named handler is identified by its name. An inline handler has none, so
 * it is identified by the registration it sits in -- method and route, plus
 * its position among inline handlers registered for the same route in the
 * file, which keeps them apart without tying the id to a line number. Both
 * keep the "file:<repo path>#<name>" shape the Go side parses.
 */
export declare function handlerSourceId(fn: HandlerFunction, registration: RegistrationShape, snapshot: ProjectSnapshot, acc: ReachabilityAccumulator, ast: typeof astns): string | undefined;
//# sourceMappingURL=reachability-handler.d.ts.map