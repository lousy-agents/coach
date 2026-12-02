import type * as astns from "typescript/unstable/ast";
import type { AstCompiler } from "./reachability-types.js";
/**
 * The nodes in a route-options object that hold a handler or a hook: each property named like one, with an array value read as
 * its elements. Empty when the object names none, as an HTTP client's config does not.
 */
export declare function routeOptionHandlers(options: astns.ObjectLiteralExpression, compiler: AstCompiler): astns.Node[];
//# sourceMappingURL=reachability-route-options.d.ts.map