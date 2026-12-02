import type * as astns from "typescript/unstable/ast";
import type { AstCompiler } from "./reachability-types.js";
/**
 * The nodes in a route-options object that hold a handler or a hook: each property named like one that the declared parameter can
 * take, with an array value read as its elements. A spread in an object that holds one is a node too, because what it spreads in
 * cannot be read. Empty when the object names none, as an HTTP client's config does not.
 */
export declare function routeOptionHandlers(options: astns.ObjectLiteralExpression, compiler: AstCompiler, takes: (name: string) => boolean): astns.Node[];
//# sourceMappingURL=reachability-route-options.d.ts.map