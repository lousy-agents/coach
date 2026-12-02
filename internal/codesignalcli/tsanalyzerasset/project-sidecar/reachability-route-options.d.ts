import type * as astns from "typescript/unstable/ast";
import type { AstCompiler } from "./reachability-types.js";
/** The properties of a route-options object that hold code a request runs: Fastify's handler and its lifecycle hooks. */
export declare const ROUTE_OPTION_HANDLERS: Set<string>;
/** What the callee's written options parameter lists itself: the only way a hook in the options is followed rather than bounded. */
export interface OptionAcceptor {
    lists(name: string): boolean;
}
/** A node a route registration hands the search; bound when the search did not read what it stands for and says so instead. */
export interface RegistrationUnit {
    node: astns.Node;
    bound?: boolean;
}
/**
 * The nodes in a route-options object that hold a handler or a hook. A `handler` key holding a function is followed, and so is
 * each function-valued hook beside it. Without one, a hook is followed only when another argument decides the call is a route
 * registration and the written parameter type lists the hook itself. Any other property holding a function, and any spread, is a
 * bound: the search did not read it, and says so. An object with neither is plain data and yields nothing.
 */
export declare function routeOptionHandlers(options: astns.ObjectLiteralExpression, compiler: AstCompiler, accepts: OptionAcceptor, holdsFunction: (property: astns.ObjectLiteralElementLike) => boolean, decidedByAnotherArgument: boolean): RegistrationUnit[];
export declare function propertyNameText(property: astns.ObjectLiteralElementLike, compiler: AstCompiler): string | undefined;
//# sourceMappingURL=reachability-route-options.d.ts.map