import type * as astns from "typescript/unstable/ast";
import type { AstCompiler } from "./reachability-types.js";
/** The keys of a route-options object that hold a handler or a hook, Fastify's among them. */
export declare const ROUTE_OPTION_HANDLERS: ReadonlySet<string>;
/** One expression a route registration hands the search to enter. */
export interface RegistrationUnit {
    node: astns.Node;
}
/**
 * What the search enters in a route-options object. Only what the object writes decides, never the declared type of the
 * parameter that takes it: a `handler` or hook-named key holding a function, a name, or a list of them is entered, and so is
 * the handler a key holds by name. Any other property that is not literal data (a spread, a variable, a call, a function under
 * another key) leaves the object as one expression the search cannot take apart, which is counted as not searched, as an
 * object argument is on main. An object written only with literal data yields nothing.
 */
export declare function routeOptionUnits(options: astns.ObjectLiteralExpression, compiler: AstCompiler): RegistrationUnit[];
export declare function propertyNameText(property: astns.ObjectLiteralElementLike, compiler: AstCompiler): string | undefined;
//# sourceMappingURL=reachability-route-options.d.ts.map