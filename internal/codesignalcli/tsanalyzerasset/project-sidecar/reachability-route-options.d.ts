import type * as astns from "typescript/unstable/ast";
import type { AstCompiler } from "./reachability-types.js";
/** The properties of a route-options object that hold code a request runs: Fastify's handler and its lifecycle hooks. */
export declare const ROUTE_OPTION_HANDLERS: Set<string>;
/**
 * What the declared options parameter positively declares: a property by name, and whether it declares any handler or hook. A
 * parameter that says nothing (any, unknown, `object`, `{}`, a `Record<string, unknown>`) declares none, so it is no evidence that
 * the argument is route options rather than a request body.
 */
export interface OptionAcceptor {
    declares(name: string): boolean;
    declaresAnyHandlerOrHook: boolean;
}
/**
 * The nodes in a route-options object that hold a handler or a hook, with an array value read as its elements. An object that names
 * `handler` is plainly route options, so each hook it names counts whatever the parameter declares. Without a `handler`, a hook
 * counts only where the parameter declares it. A spread is a node too, because what it spreads in cannot be read: when the object
 * holds a handler or a hook, or when the parameter declares one. Empty when none of that holds, as for an HTTP client's body.
 */
export declare function routeOptionHandlers(options: astns.ObjectLiteralExpression, compiler: AstCompiler, accepts: OptionAcceptor): astns.Node[];
//# sourceMappingURL=reachability-route-options.d.ts.map