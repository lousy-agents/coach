import type * as astns from "typescript/unstable/ast";
import type { AstCompiler } from "./reachability-types.js";
/** The properties of a route-options object that hold code a request runs: Fastify's handler and its lifecycle hooks. */
export declare const ROUTE_OPTION_HANDLERS: Set<string>;
/** What the declared options parameter takes: a property by name, and whether it takes any handler or hook at all. */
export interface OptionAcceptor {
    takes(name: string): boolean;
    takesAnyHandlerOrHook: boolean;
}
/**
 * The nodes in a route-options object that hold a handler or a hook: each property named like one that the declared parameter can
 * take (`handler` is always one), with an array value read as its elements. A spread is a node too, because what it spreads in
 * cannot be read: when the object holds a handler or a hook, or when the declared parameter can take one. Empty when the object
 * names none and the parameter takes none, as an HTTP client's config does.
 */
export declare function routeOptionHandlers(options: astns.ObjectLiteralExpression, compiler: AstCompiler, accepts: OptionAcceptor): astns.Node[];
//# sourceMappingURL=reachability-route-options.d.ts.map